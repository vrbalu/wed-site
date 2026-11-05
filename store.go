package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// RSVPRepository defines the persistence contract used by the application.
// This keeps the HTTP handlers independent from the concrete storage layer.
type RSVPRepository interface {
	ListInvitations() []Invitation
	FindInvitation(code string) (Invitation, bool)
	SaveInvitation(invitation Invitation) error
	UpdateInvitation(oldCode string, invitation Invitation) error
	DeleteInvitation(code string) error
	SaveRSVP(rsvp RSVP) error
	GetRSVP(code string) (RSVP, bool)
	DeleteRSVP(code string) error
}

// MemoryRepository is the in-memory fallback used for demos and tests.
type MemoryRepository struct {
	mu          sync.RWMutex
	invitations []Invitation
	responses   map[string]RSVP
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		invitations: []Invitation{
			{Code: "ALICE-BOB-7K2P", CoupleName: "Alice & Bob", Email: "alice@example.com", Guests: []string{"Alice", "Bob"}},
			{Code: "CARLA-DAN-9M4Q", CoupleName: "Carla & Dan", Email: "carla@example.com", Guests: []string{"Carla", "Dan"}},
			{Code: "EMMA-FELIX-3R8T", CoupleName: "Emma & Felix", Email: "emma@example.com", Guests: []string{"Emma", "Felix"}},
		},
		responses: map[string]RSVP{},
	}
}

func (r *MemoryRepository) ListInvitations() []Invitation {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Invitation, len(r.invitations))
	for i, invitation := range r.invitations {
		out[i] = invitation
		out[i].Guests = append([]string(nil), invitation.Guests...)
	}
	return out
}

func (r *MemoryRepository) FindInvitation(code string) (Invitation, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, invitation := range r.invitations {
		if invitation.Code == code {
			invitation.Guests = append([]string(nil), invitation.Guests...)
			return invitation, true
		}
	}

	return Invitation{}, false
}

func (r *MemoryRepository) SaveInvitation(invitation Invitation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	invitation.Code = normalizeCode(invitation.Code)
	for _, existing := range r.invitations {
		if existing.Code == invitation.Code {
			return fmt.Errorf("invitation code %s already exists", invitation.Code)
		}
	}
	invitation.Guests = append([]string(nil), invitation.Guests...)
	r.invitations = append(r.invitations, invitation)
	return nil
}

func (r *MemoryRepository) UpdateInvitation(oldCode string, invitation Invitation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	oldCode = normalizeCode(oldCode)
	invitation.Code = normalizeCode(invitation.Code)
	index := -1
	for i, existing := range r.invitations {
		if existing.Code == invitation.Code && existing.Code != oldCode {
			return fmt.Errorf("invitation code %s already exists", invitation.Code)
		}
		if existing.Code == oldCode {
			index = i
		}
	}
	if index < 0 {
		return fmt.Errorf("invitation %s does not exist", oldCode)
	}

	invitation.Guests = append([]string(nil), invitation.Guests...)
	r.invitations[index] = invitation
	if rsvp, ok := r.responses[oldCode]; ok {
		delete(r.responses, oldCode)
		rsvp.Code = invitation.Code
		rsvp.CoupleName = invitation.CoupleName
		r.responses[invitation.Code] = rsvp
	}
	return nil
}

func (r *MemoryRepository) DeleteInvitation(code string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	code = normalizeCode(code)
	for i, invitation := range r.invitations {
		if invitation.Code == code {
			r.invitations = append(r.invitations[:i], r.invitations[i+1:]...)
			delete(r.responses, code)
			return nil
		}
	}
	return fmt.Errorf("invitation %s does not exist", code)
}

func (r *MemoryRepository) SaveRSVP(rsvp RSVP) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.responses[rsvp.Code] = rsvp
	return nil
}

func (r *MemoryRepository) GetRSVP(code string) (RSVP, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rsvp, ok := r.responses[code]
	return rsvp, ok
}

func (r *MemoryRepository) DeleteRSVP(code string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.responses, normalizeCode(code))
	return nil
}

// SQLiteRepository persists invitations and RSVPs to a SQLite database.
type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dataSourceName string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite database: %w", err)
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return repo, nil
}

func (r *SQLiteRepository) migrate() error {
	if _, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS invitations (
			code TEXT PRIMARY KEY,
			couple_name TEXT NOT NULL,
			email TEXT NOT NULL,
			guest_names TEXT NOT NULL DEFAULT '[]'
		);
	`); err != nil {
		return fmt.Errorf("create invitations table: %w", err)
	}
	if _, err := r.db.Exec(`SELECT guest_names FROM invitations LIMIT 0`); err != nil {
		if _, alterErr := r.db.Exec(`ALTER TABLE invitations ADD COLUMN guest_names TEXT NOT NULL DEFAULT '[]'`); alterErr != nil {
			return fmt.Errorf("add invitation guest names: %w", alterErr)
		}
	}
	legacyRows, err := r.db.Query(`SELECT code, couple_name FROM invitations WHERE guest_names = '[]' OR guest_names = ''`)
	if err != nil {
		return fmt.Errorf("read invitation guest names: %w", err)
	}
	type legacyInvitation struct {
		code       string
		coupleName string
	}
	var legacyInvitations []legacyInvitation
	for legacyRows.Next() {
		var code, coupleName string
		if err := legacyRows.Scan(&code, &coupleName); err != nil {
			legacyRows.Close()
			return fmt.Errorf("read legacy invitation: %w", err)
		}
		legacyInvitations = append(legacyInvitations, legacyInvitation{code: code, coupleName: coupleName})
	}
	if err := legacyRows.Err(); err != nil {
		legacyRows.Close()
		return fmt.Errorf("iterate legacy invitations: %w", err)
	}
	legacyRows.Close()
	for _, invitation := range legacyInvitations {
		guestNames, err := json.Marshal(invitationGuestNames(Invitation{CoupleName: invitation.coupleName}))
		if err != nil {
			return fmt.Errorf("marshal legacy guest names: %w", err)
		}
		if _, err := r.db.Exec(`UPDATE invitations SET guest_names = ? WHERE code = ?`, string(guestNames), invitation.code); err != nil {
			return fmt.Errorf("migrate guest names for %s: %w", invitation.code, err)
		}
	}

	if _, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS rsvps (
			code TEXT PRIMARY KEY,
			couple_name TEXT NOT NULL,
			attending INTEGER NOT NULL,
			guest_count INTEGER NOT NULL,
			accommodation TEXT NOT NULL,
			allergies TEXT NOT NULL,
			message TEXT NOT NULL,
			submitted_at TEXT NOT NULL,
			guests TEXT NOT NULL
		);
	`); err != nil {
		return fmt.Errorf("create rsvps table: %w", err)
	}

	seed := []Invitation{
		{Code: "ALICE-BOB-7K2P", CoupleName: "Alice & Bob", Email: "alice@example.com"},
		{Code: "CARLA-DAN-9M4Q", CoupleName: "Carla & Dan", Email: "carla@example.com"},
		{Code: "EMMA-FELIX-3R8T", CoupleName: "Emma & Felix", Email: "emma@example.com"},
	}

	for _, invitation := range seed {
		guestNames, err := json.Marshal(invitationGuestNames(invitation))
		if err != nil {
			return fmt.Errorf("marshal seed guests: %w", err)
		}
		if _, err := r.db.Exec(
			`INSERT OR IGNORE INTO invitations (code, couple_name, email, guest_names) VALUES (?, ?, ?, ?)`,
			invitation.Code,
			invitation.CoupleName,
			invitation.Email,
			string(guestNames),
		); err != nil {
			return fmt.Errorf("seed invitation %s: %w", invitation.Code, err)
		}
	}

	return nil
}

func (r *SQLiteRepository) ListInvitations() []Invitation {
	rows, err := r.db.Query(`SELECT code, couple_name, email, guest_names FROM invitations ORDER BY code`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var invitations []Invitation
	for rows.Next() {
		var invitation Invitation
		var guestNames string
		if err := rows.Scan(&invitation.Code, &invitation.CoupleName, &invitation.Email, &guestNames); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(guestNames), &invitation.Guests)
		invitations = append(invitations, invitation)
	}
	if err := rows.Err(); err != nil {
		return nil
	}

	return invitations
}

func (r *SQLiteRepository) FindInvitation(code string) (Invitation, bool) {
	var invitation Invitation

	var guestNames string
	err := r.db.QueryRow(
		`SELECT code, couple_name, email, guest_names FROM invitations WHERE code = ?`,
		normalizeCode(code),
	).Scan(&invitation.Code, &invitation.CoupleName, &invitation.Email, &guestNames)
	if err != nil {
		return Invitation{}, false
	}
	_ = json.Unmarshal([]byte(guestNames), &invitation.Guests)

	return invitation, true
}

func (r *SQLiteRepository) SaveInvitation(invitation Invitation) error {
	guestNames, err := json.Marshal(invitation.Guests)
	if err != nil {
		return fmt.Errorf("marshal invitation guests: %w", err)
	}
	_, err = r.db.Exec(`INSERT INTO invitations (code, couple_name, email, guest_names) VALUES (?, ?, ?, ?)`,
		normalizeCode(invitation.Code), invitation.CoupleName, invitation.Email, string(guestNames))
	if err != nil {
		return fmt.Errorf("save invitation: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) UpdateInvitation(oldCode string, invitation Invitation) error {
	guestNames, err := json.Marshal(invitation.Guests)
	if err != nil {
		return fmt.Errorf("marshal invitation guests: %w", err)
	}
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin invitation update: %w", err)
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE invitations SET code = ?, couple_name = ?, email = ?, guest_names = ? WHERE code = ?`,
		normalizeCode(invitation.Code), invitation.CoupleName, invitation.Email, string(guestNames), normalizeCode(oldCode))
	if err != nil {
		return fmt.Errorf("update invitation: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check invitation update: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("invitation %s does not exist", normalizeCode(oldCode))
	}
	if _, err := tx.Exec(`UPDATE rsvps SET code = ?, couple_name = ? WHERE code = ?`,
		normalizeCode(invitation.Code), invitation.CoupleName, normalizeCode(oldCode)); err != nil {
		return fmt.Errorf("update invitation response: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit invitation update: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) DeleteInvitation(code string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin invitation deletion: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM rsvps WHERE code = ?`, normalizeCode(code)); err != nil {
		return fmt.Errorf("delete invitation response: %w", err)
	}
	result, err := tx.Exec(`DELETE FROM invitations WHERE code = ?`, normalizeCode(code))
	if err != nil {
		return fmt.Errorf("delete invitation: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check invitation deletion: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("invitation %s does not exist", normalizeCode(code))
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit invitation deletion: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) SaveRSVP(rsvp RSVP) error {
	guestBytes, err := json.Marshal(rsvp.Guests)
	if err != nil {
		return fmt.Errorf("marshal guests: %w", err)
	}

	_, err = r.db.Exec(`
		INSERT INTO rsvps (
			code,
			couple_name,
			attending,
			guest_count,
			accommodation,
			allergies,
			message,
			submitted_at,
			guests
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(code) DO UPDATE SET
			couple_name = excluded.couple_name,
			attending = excluded.attending,
			guest_count = excluded.guest_count,
			accommodation = excluded.accommodation,
			allergies = excluded.allergies,
			message = excluded.message,
			submitted_at = excluded.submitted_at,
			guests = excluded.guests
	`,
		rsvp.Code,
		rsvp.CoupleName,
		boolToInt(rsvp.Attending),
		rsvp.GuestCount,
		rsvp.Accommodation,
		rsvp.Allergies,
		rsvp.Message,
		rsvp.SubmittedAt.UTC().Format(time.RFC3339Nano),
		string(guestBytes),
	)
	if err != nil {
		return fmt.Errorf("save rsvp: %w", err)
	}

	return nil
}

func (r *SQLiteRepository) GetRSVP(code string) (RSVP, bool) {
	var (
		rsvp        RSVP
		attending   int
		submittedAt string
		guestsJSON  string
	)

	err := r.db.QueryRow(`
		SELECT code, couple_name, attending, guest_count, accommodation, allergies, message, submitted_at, guests
		FROM rsvps WHERE code = ?
	`, normalizeCode(code)).Scan(
		&rsvp.Code,
		&rsvp.CoupleName,
		&attending,
		&rsvp.GuestCount,
		&rsvp.Accommodation,
		&rsvp.Allergies,
		&rsvp.Message,
		&submittedAt,
		&guestsJSON,
	)
	if err != nil {
		return RSVP{}, false
	}

	rsvp.Attending = attending == 1
	if parsed, err := time.Parse(time.RFC3339Nano, submittedAt); err == nil {
		rsvp.SubmittedAt = parsed
	}
	if err := json.Unmarshal([]byte(guestsJSON), &rsvp.Guests); err != nil {
		rsvp.Guests = nil
	}

	return rsvp, true
}

func (r *SQLiteRepository) DeleteRSVP(code string) error {
	_, err := r.db.Exec(`DELETE FROM rsvps WHERE code = ?`, normalizeCode(code))
	if err != nil {
		return fmt.Errorf("delete rsvp: %w", err)
	}
	return nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

var (
	repo        = mustOpenRepository()
	invitations = repo.ListInvitations()
	rsvpStore   = map[string]RSVP{}
	storeMu     sync.RWMutex
)

func mustOpenRepository() RSVPRepository {
	dataSourceName := os.Getenv("DATABASE_URL")
	if dataSourceName == "" {
		dataSourceName = "wedding-rsvp.db"
	}

	repository, err := NewSQLiteRepository(dataSourceName)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize sqlite repository: %v", err))
	}

	return repository
}
