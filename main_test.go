package main

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGuestNameListUsesLocalizedConjunctions(t *testing.T) {
	names := []string{"Alice", "Bob", "Peter"}
	tests := []struct {
		language Language
		expected string
	}{
		{languageEnglish, "Alice, Bob, and Peter"},
		{languageCzech, "Alice, Bob a Peter"},
		{languageGerman, "Alice, Bob und Peter"},
	}
	for _, test := range tests {
		if got := guestNameList(names, test.language); got != test.expected {
			t.Errorf("guestNameList(%s) = %q, want %q", test.language, got, test.expected)
		}
	}
}

func TestLoadDotEnvPreservesExistingEnvironment(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(envPath, []byte("ADMIN_PASSWORD=from-file\nSMTP_HOST=smtp.example.com\n"), 0600); err != nil {
		t.Fatalf("write test env file: %v", err)
	}

	t.Setenv("ADMIN_PASSWORD", "from-process")
	previousSMTPHost, hadSMTPHost := os.LookupEnv("SMTP_HOST")
	if err := os.Unsetenv("SMTP_HOST"); err != nil {
		t.Fatalf("unset SMTP_HOST for test: %v", err)
	}
	t.Cleanup(func() {
		if hadSMTPHost {
			_ = os.Setenv("SMTP_HOST", previousSMTPHost)
		} else {
			_ = os.Unsetenv("SMTP_HOST")
		}
	})

	if err := loadDotEnv(envPath); err != nil {
		t.Fatalf("load test env file: %v", err)
	}
	if got := os.Getenv("ADMIN_PASSWORD"); got != "from-process" {
		t.Errorf(".env overwrote process ADMIN_PASSWORD: %q", got)
	}
	if got := os.Getenv("SMTP_HOST"); got != "smtp.example.com" {
		t.Errorf(".env SMTP_HOST = %q, want smtp.example.com", got)
	}
}

func TestLoadDotEnvAllowsMissingFile(t *testing.T) {
	if err := loadDotEnv(filepath.Join(t.TempDir(), ".env")); err != nil {
		t.Fatalf("missing .env should be optional: %v", err)
	}
}

func TestRenderSuccessPageWithNilInvitation(t *testing.T) {
	rr := httptest.NewRecorder()

	render(rr, "success.html", PageData{RSVP: &RSVP{Attending: true}})

	if rr.Code == http.StatusInternalServerError {
		t.Fatalf("success page should render without a nil invitation, got %d: %s", rr.Code, rr.Body.String())
	}

	if !strings.Contains(rr.Body.String(), "RSVP received") {
		t.Fatalf("success page body missing expected content: %s", rr.Body.String())
	}
}

func TestRenderRSVPPageWithoutSavedRSVP(t *testing.T) {
	rr := httptest.NewRecorder()
	invitation := Invitation{Code: "ALICE-BOB-7K2P", CoupleName: "Alice & Bob"}

	render(rr, "rsvp.html", PageData{Invitation: &invitation})

	if rr.Code == http.StatusInternalServerError {
		t.Fatalf("rsvp page should render without a saved RSVP, got %d: %s", rr.Code, rr.Body.String())
	}

	if !strings.Contains(rr.Body.String(), "Send my RSVP") {
		t.Fatalf("rsvp page body missing expected button: %s", rr.Body.String())
	}

	formPosition := strings.Index(rr.Body.String(), `id="rsvp"`)
	informationPosition := strings.Index(rr.Body.String(), `id="weekend"`)
	if formPosition < 0 || informationPosition < 0 || formPosition < informationPosition {
		t.Fatal("guest information should appear before the rsvp form")
	}
	if strings.Contains(rr.Body.String(), `<nav`) {
		t.Error("guest information should not include a section navigation menu")
	}
	if strings.Contains(rr.Body.String(), "The plan") {
		t.Error("guest information should not include the plan heading")
	}
	if strings.Contains(rr.Body.String(), "Good to know") {
		t.Error("guest information should not include the Good to know heading")
	}

	for _, expected := range []string{
		"Luky &amp; Lelaina",
		"Come celebrate with us",
		"Dear Alice and Bob,",
		"We’ve saved a place for each of you.",
		"28 August",
		"Statek &Uacute;jezd u Pl&aacute;nice",
		"field behind the venue",
		"Getting there",
		"bus 921 from Klatovy",
		"Check bus times",
		"https://idos.cz/en/vlakyautobusymhdvse/spojeni/vysledky/",
		"comfortable shoes for walking on grass",
		"A few details",
		"honzi@example.com",
		"/static/wedding.ics",
		"?code=ALICE-BOB-7K2P",
		"At the location",
		"At the scout campbase",
		"No accommodation needed",
		"Departure day",
		"RSVP",
		"Skip to RSVP form",
		"<main>",
		"<fieldset",
		`aria-describedby="guest_0_name"`,
		"Pack for the weekend",
		"Questions, ideas, or games?",
		"Honzí",
		`src="/assets/logo-transparent.png"`,
	} {
		if !strings.Contains(rr.Body.String(), expected) {
			t.Errorf("rsvp page body missing %q", expected)
		}
	}
	if strings.Contains(rr.Body.String(), `class="guest-details hidden`) {
		t.Error("guest details should remain available when JavaScript is disabled")
	}
}

func TestRSVPUsesStoredGuestRosterForDisplayAndSubmission(t *testing.T) {
	originalRepo := repo
	repo = NewMemoryRepository()
	defer func() { repo = originalRepo }()

	invitation := Invitation{
		Code:       "CARLA-DAN-9M4Q",
		CoupleName: "Carla & Dan",
		Guests:     []string{"Carla", "Dan", "Baby"},
	}
	if err := repo.UpdateInvitation(invitation.Code, invitation); err != nil {
		t.Fatalf("update invitation: %v", err)
	}

	pageResponse := httptest.NewRecorder()
	pageRequest := httptest.NewRequest(http.MethodGet, "/rsvp?code="+invitation.Code, nil)
	renderGuestPage(pageResponse, pageRequest, "rsvp.html", PageData{Invitation: &invitation})
	for _, expected := range []string{"Dear Carla, Dan, and Baby", "We’ve saved a place for each of you.", `name="guest_2_attending" value="Baby"`} {
		if !strings.Contains(pageResponse.Body.String(), expected) {
			t.Errorf("RSVP page is missing stored guest %q", expected)
		}
	}

	form := url.Values{
		"code":                  {invitation.Code},
		"guest_0_attending":     {"Carla"},
		"guest_1_attending":     {"Dan"},
		"guest_2_attending":     {"Baby"},
		"guest_0_arrival_day":   {"friday"},
		"guest_1_arrival_day":   {"saturday"},
		"guest_2_arrival_day":   {"friday"},
		"guest_0_departure_day": {"sunday"},
		"guest_1_departure_day": {"saturday"},
		"guest_2_departure_day": {"sunday"},
		"invitation_email":      {"guests@example.com"},
		"accommodation":         {"I will organise myself"},
	}
	request := httptest.NewRequest(http.MethodPost, "/rsvp", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	submitRSVP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("submit RSVP returned %d: %s", response.Code, response.Body.String())
	}

	saved, ok := repo.GetRSVP(invitation.Code)
	if !ok || len(saved.Guests) != 3 || saved.Guests[2].Name != "Baby" || !saved.Guests[2].Attending {
		t.Fatalf("stored guest roster was not accepted in RSVP submission: %+v, found=%v", saved, ok)
	}
	if saved.Guests[0].ArrivalDay != "friday" || saved.Guests[1].ArrivalDay != "saturday" {
		t.Fatalf("guest arrival days were not saved: %+v", saved.Guests)
	}
	if saved.Guests[0].DepartureDay != "sunday" || saved.Guests[1].DepartureDay != "saturday" {
		t.Fatalf("guest departure days were not saved: %+v", saved.Guests)
	}
	updatedInvitation, ok := repo.FindInvitation(invitation.Code)
	if !ok || updatedInvitation.Email != "guests@example.com" {
		t.Fatalf("invitation email was not saved: %+v, found=%v", updatedInvitation, ok)
	}
}

func TestLandingPageKeepsInvitationDetailsPrivate(t *testing.T) {
	rr := httptest.NewRecorder()
	render(rr, "landing.html", PageData{})

	for _, expected := range []string{
		"id=\"rsvp\"",
		"Invitation code",
	} {
		if !strings.Contains(rr.Body.String(), expected) {
			t.Errorf("landing page body missing %q", expected)
		}
	}

	for _, privateDetail := range []string{"id=\"weekend\"", "Statek", "The plan", "/static/wedding.ics"} {
		if strings.Contains(rr.Body.String(), privateDetail) {
			t.Errorf("landing page unexpectedly reveals %q", privateDetail)
		}
	}
}

func TestGuestLanguageFollowsSubdomain(t *testing.T) {
	tests := []struct {
		host     string
		language string
		text     string
	}{
		{host: "cs.example.com", language: "cs", text: "Bereme se"},
		{host: "cz.example.com:8080", language: "cs", text: "Bereme se"},
		{host: "de.example.com", language: "de", text: "Wir heiraten"},
		{host: "en.example.com", language: "en", text: "getting married"},
		{host: "localhost:8080", language: "en", text: "getting married"},
	}

	for _, test := range tests {
		t.Run(test.host, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://"+test.host+"/", nil)
			res := httptest.NewRecorder()

			renderGuestPage(res, req, "landing.html", PageData{})

			if !strings.Contains(res.Body.String(), `lang="`+test.language+`"`) {
				t.Errorf("page language does not match host %q: %s", test.host, res.Body.String())
			}
			if !strings.Contains(res.Body.String(), test.text) {
				t.Errorf("page text for host %q does not contain %q", test.host, test.text)
			}
		})
	}
}

func TestGermanRSVPUsesTranslatedLabelsAndStableValues(t *testing.T) {
	invitation := Invitation{Code: "ALICE-BOB-7K2P", CoupleName: "Alice & Bob"}
	req := httptest.NewRequest(http.MethodGet, "http://de.example.com/rsvp", nil)
	res := httptest.NewRecorder()

	renderGuestPage(res, req, "rsvp.html", PageData{Invitation: &invitation})
	body := res.Body.String()

	for _, expected := range []string{
		`lang="de"`,
		"Wir haben die Location von Freitag bis Sonntag für uns – genug Zeit, um anzukommen, uns einzurichten und das Wochenende zu genießen.",
		"Feiert mit uns unsere Hochzeit",
		"Wir haben für euch alle einen Platz vorgesehen.",
		"Allergien oder Ernährungswünsche",
		"Anreisetag",
		"Freitag",
		"Samstag",
		"Rückmeldung senden",
		"Anna · anna@example.com",
		`name="accommodation" value="I will organise myself"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("German RSVP page missing %q", expected)
		}
	}
	if strings.Contains(body, "honzi@example.com") {
		t.Error("German RSVP page should show Anna as the witness, not Honzí")
	}
}

func TestSingleGuestRSVPUsesSingularCzechAndGerman(t *testing.T) {
	tests := []struct {
		host     string
		expected []string
	}{
		{
			host: "cs.example.com",
			expected: []string{
				"Přijď s námi oslavit naši svatbu",
				"Milá Anno!",
				"Máme pro tebe připravené místo.",
				"Dej nám vědět, jestli se můžeš přidat.",
			},
		},
		{
			host: "de.example.com",
			expected: []string{
				"Feiere mit uns unsere Hochzeit",
				"Liebe Anna,",
				"Wir haben die Location von Freitag bis Sonntag für uns – genug Zeit, um anzukommen, uns einzurichten und das Wochenende zu genießen.",
				"Wir haben einen Platz für dich reserviert.",
				"Sag uns Bescheid, ob du mit uns feiern kannst.",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.host, func(t *testing.T) {
			invitation := Invitation{
				Code:       "ANNA-TEST-1234",
				CoupleName: "Anna",
				Guests:     []string{"Anna"},
			}
			request := httptest.NewRequest(http.MethodGet, "http://"+test.host+"/rsvp", nil)
			response := httptest.NewRecorder()
			renderGuestPage(response, request, "rsvp.html", PageData{Invitation: &invitation})
			for _, expected := range test.expected {
				if !strings.Contains(response.Body.String(), expected) {
					t.Errorf("single-guest RSVP for %s is missing %q", test.host, expected)
				}
			}
		})
	}
}

func TestInvalidInvitationErrorUsesHostLanguage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://cs.example.com/", nil)
	res := httptest.NewRecorder()

	renderGuestPage(res, req, "landing.html", PageData{ErrorKey: errorInvalidInvitation})

	if !strings.Contains(res.Body.String(), "Tento kód pozvánky se nepodařilo najít") {
		t.Fatalf("Czech page should show a Czech invitation error: %s", res.Body.String())
	}
}

func TestCalendarExportUsesHostLanguage(t *testing.T) {
	tests := []struct {
		host        string
		summary     string
		description string
	}{
		{
			host:        "en.example.com",
			summary:     "SUMMARY;LANGUAGE=en:Luky and Lelaina's Wedding",
			description: "DESCRIPTION;LANGUAGE=en:Ceremony at 11:00 local time.",
		},
		{
			host:        "cs.example.com",
			summary:     "SUMMARY;LANGUAGE=cs:Svatba Lukyho a Lelainy",
			description: "DESCRIPTION;LANGUAGE=cs:Obřad začíná v 11:00 místního času.",
		},
		{
			host:        "de.example.com",
			summary:     "SUMMARY;LANGUAGE=de:Hochzeit von Luky und Lelaina",
			description: "DESCRIPTION;LANGUAGE=de:Die Trauung beginnt um 11:00 Uhr Ortszeit.",
		},
	}

	for _, test := range tests {
		t.Run(test.host, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://"+test.host+"/static/wedding.ics?code=ALICE-BOB-7K2P", nil)
			res := httptest.NewRecorder()

			calendarHandler(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("calendar export returned %d", res.Code)
			}
			if res.Header().Get("Content-Type") != "text/calendar; charset=utf-8" {
				t.Errorf("unexpected calendar content type: %q", res.Header().Get("Content-Type"))
			}
			if !strings.Contains(res.Body.String(), test.summary) || !strings.Contains(res.Body.String(), test.description) {
				t.Errorf("calendar export for %q is not localized: %s", test.host, res.Body.String())
			}

			for _, line := range strings.Split(strings.TrimSuffix(res.Body.String(), "\r\n"), "\r\n") {
				if len([]byte(line)) > 75 {
					t.Errorf("calendar line exceeds 75 octets: %q", line)
				}
			}
		})
	}
}

func TestCalendarExportRequiresValidInvitationCode(t *testing.T) {
	for _, requestURL := range []string{
		"http://en.example.com/static/wedding.ics",
		"http://en.example.com/static/wedding.ics?code=INVALID",
	} {
		req := httptest.NewRequest(http.MethodGet, requestURL, nil)
		res := httptest.NewRecorder()

		calendarHandler(res, req)

		if res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/" {
			t.Errorf("calendar request %q should redirect to the code entry page", requestURL)
		}
	}
}

func TestSubmitRSVPStoresPerGuestAttendanceAndAllergies(t *testing.T) {
	originalRepo := repo
	repo = NewMemoryRepository()
	defer func() {
		repo = originalRepo
	}()

	form := url.Values{}
	form.Set("code", "ALICE-BOB-7K2P")
	form.Set("guest_0_attending", "Alice")
	form.Set("guest_0_allergies", "Peanuts")
	form.Set("guest_0_arrival_day", "friday")
	form.Set("guest_0_departure_day", "sunday")
	form.Set("guest_1_attending", "Bob")
	form.Set("guest_1_allergies", "Gluten")
	form.Set("guest_1_arrival_day", "saturday")
	form.Set("guest_1_departure_day", "saturday")
	form.Set("accommodation", "I will organise myself")
	form.Set("message", "Thanks!")

	req := httptest.NewRequest(http.MethodPost, "/rsvp", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res := httptest.NewRecorder()
	submitRSVP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("submitRSVP should succeed, got %d: %s", res.Code, res.Body.String())
	}

	storeMu.RLock()
	defer storeMu.RUnlock()

	stored, ok := rsvpStore["ALICE-BOB-7K2P"]
	if !ok {
		t.Fatal("RSVP was not saved")
	}

	if len(stored.Guests) != 2 {
		t.Fatalf("expected 2 guest records, got %d", len(stored.Guests))
	}

	if !stored.Guests[0].Attending || stored.Guests[0].Allergies != "Peanuts" {
		t.Fatalf("first guest record was not saved correctly: %+v", stored.Guests[0])
	}

	if !stored.Guests[1].Attending || stored.Guests[1].Allergies != "Gluten" {
		t.Fatalf("second guest record was not saved correctly: %+v", stored.Guests[1])
	}

	if stored.Accommodation != "I will organise myself" {
		t.Fatalf("accommodation was not saved correctly: %q", stored.Accommodation)
	}
	if stored.Guests[0].ArrivalDay != "friday" || stored.Guests[1].ArrivalDay != "saturday" {
		t.Fatalf("arrival days were not saved correctly: %+v", stored.Guests)
	}
	if stored.Guests[0].DepartureDay != "sunday" || stored.Guests[1].DepartureDay != "saturday" {
		t.Fatalf("departure days were not saved correctly: %+v", stored.Guests)
	}
}

func TestSubmitRSVPNotifiesAfterSavingEvenWhenEmailFails(t *testing.T) {
	originalRepo := repo
	originalNotifier := rsvpEmailNotifier
	repo = NewMemoryRepository()
	defer func() {
		repo = originalRepo
		rsvpEmailNotifier = originalNotifier
	}()

	called := false
	savedBeforeNotification := false
	rsvpEmailNotifier = func(rsvp RSVP) error {
		called = true
		_, savedBeforeNotification = repo.GetRSVP(rsvp.Code)
		return errors.New("temporary SMTP failure")
	}
	form := url.Values{
		"code":                  {"ALICE-BOB-7K2P"},
		"guest_0_attending":     {"Alice"},
		"guest_0_arrival_day":   {"friday"},
		"guest_0_departure_day": {"sunday"},
		"accommodation":         {"I will organise myself"},
	}
	request := httptest.NewRequest(http.MethodPost, "/rsvp", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	submitRSVP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("email failure should not reject a saved RSVP, got %d: %s", response.Code, response.Body.String())
	}
	if !called || !savedBeforeNotification {
		t.Fatal("email notification was not attempted after the RSVP was saved")
	}
}

func TestBuildRSVPNotificationIncludesGuestAndArrivalDetails(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_FROM", "Wedding RSVP <rsvp@example.com>")
	t.Setenv("RSVP_NOTIFICATION_TO", "host@example.com")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_USERNAME", "mailer")
	t.Setenv("SMTP_PASSWORD", "test-password")

	config, enabled, err := smtpConfigFromEnv()
	if err != nil || !enabled {
		t.Fatalf("valid SMTP configuration should enable notifications: enabled=%v err=%v", enabled, err)
	}
	message := string(buildRSVPNotification(config, RSVP{
		Code:       "ALICE-BOB-7K2P",
		CoupleName: "Alice & Bob",
		GuestCount: 1,
		Guests: []Guest{{
			Name:       "Alice",
			Attending:  true,
			ArrivalDay: "friday",
			Allergies:  "Nuts",
		}},
		Accommodation: "I will organise myself",
		Message:       "See you soon!",
	}))
	for _, expected := range []string{
		"host@example.com",
		"Invitation: ALICE-BOB-7K2P (Alice & Bob)",
		"Alice: attending, arriving friday",
		"Allergies/dietary needs: Nuts",
		"See you soon!",
	} {
		if !strings.Contains(message, expected) {
			t.Errorf("email notification is missing %q", expected)
		}
	}
}

func TestSubmitRSVPRequiresValidArrivalDayForAttendingGuests(t *testing.T) {
	for _, arrivalDay := range []string{"", "sunday"} {
		t.Run(arrivalDay, func(t *testing.T) {
			originalRepo := repo
			repo = NewMemoryRepository()
			defer func() { repo = originalRepo }()

			form := url.Values{
				"code":                {"ALICE-BOB-7K2P"},
				"guest_0_attending":   {"Alice"},
				"guest_0_arrival_day": {arrivalDay},
				"accommodation":       {"I will organise myself"},
			}
			request := httptest.NewRequest(http.MethodPost, "/rsvp", strings.NewReader(form.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			submitRSVP(response, request)

			if !strings.Contains(response.Body.String(), "Please choose whether each attending guest will arrive on Friday or Saturday.") {
				t.Fatalf("missing or invalid arrival day should show a validation error: %s", response.Body.String())
			}
			if _, ok := repo.GetRSVP("ALICE-BOB-7K2P"); ok {
				t.Fatal("RSVP was saved without a valid arrival day")
			}
		})
	}
}

func TestSQLiteInvitationCRUDKeepsResponseOnCodeChange(t *testing.T) {
	repository, err := NewSQLiteRepository(filepath.Join(t.TempDir(), "rsvp.db"))
	if err != nil {
		t.Fatalf("create sqlite repository: %v", err)
	}
	defer repository.db.Close()

	invitation := Invitation{
		Code:       "TEST-GUEST-1",
		CoupleName: "Test Guest",
		Guests:     []string{"Test", "Guest"},
	}
	if err := repository.SaveInvitation(invitation); err != nil {
		t.Fatalf("save invitation: %v", err)
	}
	if err := repository.SaveRSVP(RSVP{
		Code:        invitation.Code,
		CoupleName:  invitation.CoupleName,
		Attending:   true,
		GuestCount:  1,
		SubmittedAt: time.Now(),
		Guests:      []Guest{{Name: "Test", Attending: true, ArrivalDay: "friday"}},
	}); err != nil {
		t.Fatalf("save response: %v", err)
	}

	invitation.Code = "TEST-GUEST-2"
	invitation.CoupleName = "Updated Guest"
	invitation.Guests = []string{"Updated", "Guest", "Extra"}
	if err := repository.UpdateInvitation("TEST-GUEST-1", invitation); err != nil {
		t.Fatalf("update invitation: %v", err)
	}
	updated, ok := repository.FindInvitation(invitation.Code)
	if !ok || len(updated.Guests) != 3 || updated.Guests[0] != "Updated" {
		t.Fatalf("updated invitation roster was not persisted: %+v", updated)
	}
	rsvp, ok := repository.GetRSVP(invitation.Code)
	if !ok || rsvp.Code != invitation.Code || rsvp.CoupleName != invitation.CoupleName || !rsvp.Attending {
		t.Fatalf("response was not moved with invitation code: %+v, found=%v", rsvp, ok)
	}
	if len(rsvp.Guests) != 1 || rsvp.Guests[0].ArrivalDay != "friday" {
		t.Fatalf("guest arrival day was not persisted in SQLite: %+v", rsvp.Guests)
	}
	if err := repository.DeleteRSVP(invitation.Code); err != nil {
		t.Fatalf("delete response: %v", err)
	}
	if _, ok := repository.GetRSVP(invitation.Code); ok {
		t.Fatal("response still exists after deletion")
	}
	if err := repository.DeleteInvitation(invitation.Code); err != nil {
		t.Fatalf("delete invitation: %v", err)
	}
	if _, ok := repository.FindInvitation(invitation.Code); ok {
		t.Fatal("invitation still exists after deletion")
	}
}

func TestSQLiteMigrationAddsLegacyGuestRoster(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "legacy.db")
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open legacy database: %v", err)
	}
	if _, err := database.Exec(`CREATE TABLE invitations (code TEXT PRIMARY KEY, couple_name TEXT NOT NULL, email TEXT NOT NULL)`); err != nil {
		t.Fatalf("create legacy invitations table: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO invitations (code, couple_name, email) VALUES (?, ?, ?)`, "LEGACY-CODE", "Legacy One & Legacy Two", "legacy@example.com"); err != nil {
		t.Fatalf("insert legacy invitation: %v", err)
	}
	if err := database.Close(); err != nil {
		t.Fatalf("close legacy database: %v", err)
	}

	repository, err := NewSQLiteRepository(databasePath)
	if err != nil {
		t.Fatalf("migrate legacy database: %v", err)
	}
	defer repository.db.Close()

	invitation, ok := repository.FindInvitation("LEGACY-CODE")
	if !ok || len(invitation.Guests) != 2 || invitation.Guests[0] != "Legacy One" || invitation.Guests[1] != "Legacy Two" {
		t.Fatalf("legacy guest roster was not migrated: %+v, found=%v", invitation, ok)
	}
}

func TestAdminCRUDHandlers(t *testing.T) {
	originalRepo := repo
	originalInvitations := invitations
	repo = NewMemoryRepository()
	defer func() {
		repo = originalRepo
		invitations = originalInvitations
	}()

	getRequest := httptest.NewRequest(http.MethodGet, "/admin", nil)
	getRequest.AddCookie(&http.Cookie{Name: "wedding_admin", Value: "authenticated"})
	getResponse := httptest.NewRecorder()
	adminHandler(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("admin page returned %d: %s", getResponse.Code, getResponse.Body.String())
	}
	for _, expected := range []string{"Weekend overview", "Guests in total", "Arriving Friday", "Arriving Saturday", "Departing Saturday", "Departing Sunday", "Accommodation", "Allergies by guest", "Download CSV", "Edit responses"} {
		if !strings.Contains(getResponse.Body.String(), expected) {
			t.Errorf("admin page is missing %q", expected)
		}
	}

	editRequest := httptest.NewRequest(http.MethodGet, "/admin/responses", nil)
	editRequest.AddCookie(&http.Cookie{Name: "wedding_admin", Value: "authenticated"})
	editResponse := httptest.NewRecorder()
	adminHandler(editResponse, editRequest)
	if editResponse.Code != http.StatusOK {
		t.Fatalf("admin responses page returned %d: %s", editResponse.Code, editResponse.Body.String())
	}
	for _, expected := range []string{"Add invitation", "Save changes", "Delete invitation", "guest_name_0", "guest_arrival_day_0", "guest_departure_day_0", "At the location", "Scout campbase", "No accommodation needed"} {
		if !strings.Contains(editResponse.Body.String(), expected) {
			t.Errorf("admin responses page is missing %q", expected)
		}
	}
	if strings.Contains(editResponse.Body.String(), "overflow-x-auto") || strings.Contains(editResponse.Body.String(), "min-w-[1280px]") {
		t.Error("admin responses page should not use a wide scrolling table")
	}

	csvRequest := httptest.NewRequest(http.MethodGet, "/admin/allergies.csv", nil)
	csvRequest.AddCookie(&http.Cookie{Name: "wedding_admin", Value: "authenticated"})
	csvResponse := httptest.NewRecorder()
	adminHandler(csvResponse, csvRequest)
	if csvResponse.Code != http.StatusOK {
		t.Fatalf("allergy CSV returned %d: %s", csvResponse.Code, csvResponse.Body.String())
	}
	if got := csvResponse.Header().Get("Content-Disposition"); got != `attachment; filename="allergies-by-guest.csv"` {
		t.Errorf("unexpected CSV download header: %q", got)
	}
	if !strings.Contains(csvResponse.Body.String(), "Guest,Allergies or dietary needs") {
		t.Errorf("allergy CSV is missing headers: %s", csvResponse.Body.String())
	}

	postAdminForm(t, url.Values{
		"action":      {"create"},
		"code":        {"new-guest-123"},
		"couple_name": {"New Guest"},
		"email":       {"new@example.com"},
		"guests":      {"New\nGuest"},
	})

	postAdminForm(t, url.Values{
		"action":                {"update"},
		"old_code":              {"NEW-GUEST-123"},
		"code":                  {"UPDATED-GUEST-123"},
		"couple_name":           {"Updated Guest"},
		"email":                 {"updated@example.com"},
		"guest_name_0":          {"New"},
		"guest_attending_0":     {"1"},
		"guest_allergies_0":     {"Nuts"},
		"guest_arrival_day_0":   {"saturday"},
		"guest_departure_day_0": {"sunday"},
		"guest_name_1":          {""},
		"new_guests":            {"Pat"},
		"has_response":          {"1"},
		"accommodation":         {"I will organise myself"},
		"message":               {"Edited by admin"},
	})

	updated, ok := repo.FindInvitation("UPDATED-GUEST-123")
	if !ok || len(updated.Guests) != 2 || updated.Guests[1] != "Pat" {
		t.Fatalf("admin update did not replace invitation roster: %+v, found=%v", updated, ok)
	}
	if updated.Email != "updated@example.com" {
		t.Fatalf("admin update did not save invitation email: %q", updated.Email)
	}
	rsvp, ok := repo.GetRSVP(updated.Code)
	if !ok || !rsvp.Attending || rsvp.GuestCount != 1 || rsvp.Guests[0].Allergies != "Nuts" || rsvp.Guests[0].ArrivalDay != "saturday" || rsvp.Guests[0].DepartureDay != "sunday" || rsvp.Message != "Edited by admin" {
		t.Fatalf("admin update did not save response: %+v, found=%v", rsvp, ok)
	}

	postAdminForm(t, url.Values{
		"action":       {"update"},
		"old_code":     {"UPDATED-GUEST-123"},
		"code":         {"UPDATED-GUEST-123"},
		"couple_name":  {"Updated Guest"},
		"guest_name_0": {"New"},
		"guest_name_1": {"Pat"},
	})
	if _, ok := repo.GetRSVP(updated.Code); ok {
		t.Fatal("admin update did not remove the response when unchecked")
	}

	postAdminForm(t, url.Values{"action": {"delete"}, "code": {updated.Code}})
	if _, ok := repo.FindInvitation(updated.Code); ok {
		t.Fatal("admin delete did not remove invitation")
	}
}

func postAdminForm(t *testing.T, values url.Values) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/admin", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "wedding_admin", Value: "authenticated"})
	response := httptest.NewRecorder()
	adminHandler(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("admin action %q returned %d: %s", values.Get("action"), response.Code, response.Body.String())
	}
}
