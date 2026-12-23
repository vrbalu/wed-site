package main

import "time"

// Invitation represents the invitee information tied to a unique RSVP code.
// In a production system this data would likely come from a database table
// such as invitations with fields like id, code, couple_name, created_at.
type Invitation struct {
	Code       string
	CoupleName string
	Email      string
	Guests     []string
}

// Guest represents one guest on an invitation.
type Guest struct {
	Name         string
	Attending    bool
	Allergies    string
	ArrivalDay   string
	DepartureDay string
}

// RSVP stores the full response for a single invitation code.
type RSVP struct {
	Code          string
	CoupleName    string
	Attending     bool
	GuestCount    int
	Accommodation string
	Allergies     string
	Message       string
	SubmittedAt   time.Time
	Guests        []Guest
}

// PageData is used for rendering the public-facing pages.
type PageData struct {
	Invitation *Invitation
	RSVP       *RSVP
	HasRSVP    bool
	Error      string
	ErrorKey   string
	Language   Language
	Text       Translation
}

// AdminData is used by the admin dashboard.
type AdminData struct {
	TotalInvitations   int
	Responses          int
	AttendingCouples   int
	AttendingGuests    int
	TotalGuests        int
	FridayGuests       int
	SaturdayGuests     int
	SaturdayDepartures int
	SundayDepartures   int
	Accommodations     []AdminCount
	Allergies          []AdminAllergy
	Rows               []AdminRow
	Error              string
}

type AdminCount struct {
	Label string
	Value int
}

type AdminAllergy struct {
	Name  string
	Needs string
}

// AdminRow groups a single invitation with its optional RSVP response.
type AdminRow struct {
	Invitation Invitation
	RSVP       *RSVP
	Guests     []AdminGuest
}

type AdminGuest struct {
	Name         string
	Attending    bool
	Allergies    string
	ArrivalDay   string
	DepartureDay string
}
