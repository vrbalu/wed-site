package main

import (
	"encoding/csv"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"time"
)

// --------------------------------------------------
// Landing page
// --------------------------------------------------

func landingHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	code := normalizeCode(
		r.URL.Query().Get("code"),
	)

	if code == "" {
		renderGuestPage(
			w,
			r,
			"landing.html",
			PageData{},
		)
		return
	}

	invitation, ok := getInvitation(code)

	if !ok {
		renderGuestPage(
			w,
			r,
			"landing.html",
			PageData{
				ErrorKey: errorInvalidInvitation,
			},
		)
		return
	}

	http.Redirect(
		w,
		r,
		"/rsvp?code="+urlQuery(invitation.Code),
		http.StatusSeeOther,
	)
}

// --------------------------------------------------
// RSVP
// --------------------------------------------------

func rsvpHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch r.Method {
	case http.MethodGet:
		showRSVP(w, r)

	case http.MethodPost:
		submitRSVP(w, r)

	default:
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	}
}

// GET /rsvp?code=ALICE-BOB-7K2P
func showRSVP(
	w http.ResponseWriter,
	r *http.Request,
) {
	code := normalizeCode(
		r.URL.Query().Get("code"),
	)

	invitation, ok := getInvitation(code)

	if !ok {
		http.Redirect(
			w,
			r,
			"/",
			http.StatusSeeOther,
		)
		return
	}

	rsvp, hasRSVP := repo.GetRSVP(invitation.Code)

	var rsvpPtr *RSVP

	if hasRSVP {
		copy := rsvp
		rsvpPtr = &copy
	}

	renderGuestPage(
		w,
		r,
		"rsvp.html",
		PageData{
			Invitation: &invitation,
			RSVP:       rsvpPtr,
			HasRSVP:    hasRSVP,
		},
	)
}

// POST /rsvp
func submitRSVP(
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			"Invalid form submission",
			http.StatusBadRequest,
		)
		return
	}

	code := normalizeCode(
		r.FormValue("code"),
	)

	invitation, ok := getInvitation(code)

	if !ok {
		http.Error(
			w,
			"Invalid invitation code",
			http.StatusBadRequest,
		)
		return
	}

	// -----------------------------------------------
	// Attendance by guest name
	// -----------------------------------------------

	guestNames := invitationGuestNames(invitation)
	guests := make([]Guest, 0, len(guestNames))
	allergiesParts := make([]string, 0, len(guestNames))
	anyAttending := false
	guestCount := 0

	for i, guestName := range guestNames {
		attendingValue := r.FormValue(fmt.Sprintf("guest_%d_attending", i))
		attending := attendingValue == guestName
		arrivalDay := strings.TrimSpace(r.FormValue(fmt.Sprintf("guest_%d_arrival_day", i)))
		if attending && arrivalDay != "friday" && arrivalDay != "saturday" {
			renderGuestPage(
				w,
				r,
				"rsvp.html",
				PageData{
					Invitation: &invitation,
					ErrorKey:   errorArrival,
				},
			)
			return
		}
		departureDay := strings.TrimSpace(r.FormValue(fmt.Sprintf("guest_%d_departure_day", i)))
		if attending && departureDay != "saturday" && departureDay != "sunday" {
			renderGuestPage(
				w,
				r,
				"rsvp.html",
				PageData{
					Invitation: &invitation,
					ErrorKey:   errorDeparture,
				},
			)
			return
		}
		allergies := strings.TrimSpace(
			r.FormValue(fmt.Sprintf("guest_%d_allergies", i)),
		)

		if len(allergies) > 500 {
			renderGuestPage(
				w,
				r,
				"rsvp.html",
				PageData{
					Invitation: &invitation,
					ErrorKey:   errorAllergies,
				},
			)
			return
		}

		if attending {
			anyAttending = true
			guestCount++
		}

		if allergies != "" {
			allergiesParts = append(allergiesParts, fmt.Sprintf("%s: %s", guestName, allergies))
		}

		guests = append(guests, Guest{
			Name:         guestName,
			Attending:    attending,
			Allergies:    allergies,
			ArrivalDay:   arrivalDay,
			DepartureDay: departureDay,
		})
	}

	// -----------------------------------------------
	// Other fields
	// -----------------------------------------------

	invitationEmail := strings.TrimSpace(r.FormValue("invitation_email"))
	if len(invitationEmail) > 254 {
		renderGuestPage(w, r, "rsvp.html", PageData{
			Invitation: &invitation,
			ErrorKey:   errorInvitationEmail,
		})
		return
	}
	if invitationEmail != "" {
		address, err := mail.ParseAddress(invitationEmail)
		if err != nil || address.Address != invitationEmail {
			renderGuestPage(w, r, "rsvp.html", PageData{
				Invitation: &invitation,
				ErrorKey:   errorInvitationEmail,
			})
			return
		}
	}

	accommodation := strings.TrimSpace(
		r.FormValue("accommodation"),
	)
	if accommodation != "at the location" &&
		accommodation != "scout campbase" &&
		accommodation != "I will organise myself" &&
		accommodation != "no accommodation needed" &&
		accommodation != "If you find me place, it will be awsome!" {
		renderGuestPage(
			w,
			r,
			"rsvp.html",
			PageData{
				Invitation: &invitation,
				ErrorKey:   errorAccommodation,
			},
		)
		return
	}

	message := strings.TrimSpace(
		r.FormValue("message"),
	)

	if len(message) > 1000 {
		renderGuestPage(
			w,
			r,
			"rsvp.html",
			PageData{
				Invitation: &invitation,
				ErrorKey:   errorMessage,
			},
		)
		return
	}

	// -----------------------------------------------
	// Save RSVP
	// -----------------------------------------------

	rsvp := RSVP{
		Code:          invitation.Code,
		CoupleName:    invitation.CoupleName,
		Attending:     anyAttending,
		GuestCount:    guestCount,
		Accommodation: accommodation,
		Allergies:     strings.Join(allergiesParts, "; "),
		Message:       message,
		SubmittedAt:   time.Now(),
		Guests:        guests,
	}

	invitation.Email = invitationEmail
	if err := repo.UpdateInvitation(invitation.Code, invitation); err != nil {
		renderGuestPage(
			w,
			r,
			"rsvp.html",
			PageData{
				Invitation: &invitation,
				ErrorKey:   errorSave,
			},
		)
		return
	}

	if err := repo.SaveRSVP(rsvp); err != nil {
		renderGuestPage(
			w,
			r,
			"rsvp.html",
			PageData{
				Invitation: &invitation,
				ErrorKey:   errorSave,
			},
		)
		return
	}

	storeMu.Lock()
	rsvpStore[invitation.Code] = rsvp
	storeMu.Unlock()
	if err := rsvpEmailNotifier(rsvp); err != nil {
		log.Printf("send RSVP email notification: %v", err)
	}

	renderGuestPage(
		w,
		r,
		"success.html",
		PageData{
			Invitation: &invitation,
			RSVP:       &rsvp,
			HasRSVP:    true,
		},
	)
}

// --------------------------------------------------
// Admin login
// --------------------------------------------------

func adminLoginHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch r.Method {

	case http.MethodGet:
		render(
			w,
			"admin-login.html",
			PageData{},
		)

	case http.MethodPost:
		password := os.Getenv("ADMIN_PASSWORD")

		if password == "" {
			password = "change-me"
		}

		if r.FormValue("password") != password {
			render(
				w,
				"admin-login.html",
				PageData{
					Error: "Incorrect password.",
				},
			)
			return
		}

		http.SetCookie(
			w,
			&http.Cookie{
				Name:     "wedding_admin",
				Value:    "authenticated",
				Path:     "/admin",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   r.TLS != nil,
				MaxAge:   8 * 60 * 60,
			},
		)

		http.Redirect(
			w,
			r,
			"/admin",
			http.StatusSeeOther,
		)

	default:
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	}
}

// --------------------------------------------------
// Admin dashboard
// --------------------------------------------------

func adminHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !isAdmin(r) {
		http.Redirect(
			w,
			r,
			"/admin/login",
			http.StatusSeeOther,
		)

		return
	}

	if r.URL.Path == "/admin/allergies.csv" {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data := buildAdminData("")
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="allergies-by-guest.csv"`)
		writer := csv.NewWriter(w)
		_ = writer.Write([]string{"Guest", "Allergies or dietary needs"})
		for _, allergy := range data.Allergies {
			_ = writer.Write([]string{allergy.Name, allergy.Needs})
		}
		writer.Flush()
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form submission", http.StatusBadRequest)
			return
		}
		if err := handleAdminAction(r); err != nil {
			if r.URL.Path == "/admin/responses" {
				renderAdminResponses(w, err.Error())
			} else {
				renderAdmin(w, err.Error())
			}
			return
		}
		if r.URL.Path == "/admin/responses" {
			http.Redirect(w, r, "/admin/responses", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
		}
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path == "/admin/responses" {
		renderAdminResponses(w, "")
		return
	}
	renderAdmin(w, "")
}

func buildAdminData(adminError string) AdminData {

	invitations = repo.ListInvitations()
	data := AdminData{
		TotalInvitations: len(invitations),
		Error:            adminError,
	}
	accommodationCounts := map[string]int{}
	allergies := []AdminAllergy{}

	for _, invitation := range invitations {
		row := AdminRow{
			Invitation: invitation,
		}
		data.TotalGuests += len(invitationGuestNames(invitation))

		if rsvp, ok := repo.GetRSVP(invitation.Code); ok {
			data.Responses++
			copy := rsvp
			row.RSVP = &copy
		}

		responseGuests := map[string]Guest{}
		if row.RSVP != nil {
			for _, guest := range row.RSVP.Guests {
				responseGuests[guest.Name] = guest
			}
		}
		for _, name := range invitation.Guests {
			guest := AdminGuest{Name: name}
			if response, ok := responseGuests[name]; ok {
				guest.Attending = response.Attending
				guest.Allergies = response.Allergies
				guest.ArrivalDay = response.ArrivalDay
				guest.DepartureDay = response.DepartureDay
			}
			row.Guests = append(row.Guests, guest)
		}

		if row.RSVP != nil {
			accommodationCounts[row.RSVP.Accommodation]++

			if row.RSVP.Attending {
				data.AttendingCouples++
			}

			for _, guest := range row.RSVP.Guests {
				if guest.Attending {
					data.AttendingGuests++
					switch guest.ArrivalDay {
					case "friday":
						data.FridayGuests++
					case "saturday":
						data.SaturdayGuests++
					}
					if guest.DepartureDay == "saturday" {
						data.SaturdayDepartures++
					}
					if guest.DepartureDay == "sunday" {
						data.SundayDepartures++
					}
					if strings.TrimSpace(guest.Allergies) != "" {
						allergies = append(allergies, AdminAllergy{
							Name:  guest.Name,
							Needs: guest.Allergies,
						})
					}
				}
			}
		}

		data.Rows = append(
			data.Rows,
			row,
		)
	}

	data.Accommodations = []AdminCount{
		{Label: "At the location", Value: accommodationCounts["at the location"]},
		{Label: "Scout campbase", Value: accommodationCounts["scout campbase"]},
		{Label: "I organise my own", Value: accommodationCounts["I will organise myself"]},
		{Label: "No accommodation needed", Value: accommodationCounts["no accommodation needed"]},
	}
	data.Allergies = allergies
	return data
}

func renderAdmin(w http.ResponseWriter, adminError string) {
	render(
		w,
		"admin.html",
		buildAdminData(adminError),
	)
}

func renderAdminResponses(w http.ResponseWriter, adminError string) {
	render(
		w,
		"admin-responses.html",
		buildAdminData(adminError),
	)
}

func handleAdminAction(r *http.Request) error {
	switch r.FormValue("action") {
	case "create":
		invitation, err := invitationFromForm(r)
		if err != nil {
			return err
		}
		return repo.SaveInvitation(invitation)

	case "update":
		invitation, err := invitationFromForm(r)
		if err != nil {
			return err
		}
		oldCode := normalizeCode(r.FormValue("old_code"))
		if oldCode == "" {
			return fmt.Errorf("The original invitation code is required.")
		}
		var response *RSVP
		if r.FormValue("has_response") == "1" {
			responseGuests := make([]Guest, 0, len(invitation.Guests))
			for i := 0; ; i++ {
				formName, exists := r.Form[fmt.Sprintf("guest_name_%d", i)]
				if !exists {
					break
				}
				name := strings.TrimSpace(formName[0])
				if name == "" {
					continue
				}
				guestAllergies := strings.TrimSpace(r.FormValue(fmt.Sprintf("guest_allergies_%d", i)))
				if len(guestAllergies) > 500 {
					return fmt.Errorf("Allergies must be 500 characters or fewer.")
				}
				arrivalDay := strings.TrimSpace(r.FormValue(fmt.Sprintf("guest_arrival_day_%d", i)))
				if arrivalDay != "" && arrivalDay != "friday" && arrivalDay != "saturday" {
					return fmt.Errorf("Choose a valid guest arrival day.")
				}
				departureDay := strings.TrimSpace(r.FormValue(fmt.Sprintf("guest_departure_day_%d", i)))
				if departureDay != "" && departureDay != "saturday" && departureDay != "sunday" {
					return fmt.Errorf("Choose a valid guest departure day.")
				}
				responseGuests = append(responseGuests, Guest{
					Name:         name,
					Attending:    r.FormValue(fmt.Sprintf("guest_attending_%d", i)) == "1",
					Allergies:    guestAllergies,
					ArrivalDay:   arrivalDay,
					DepartureDay: departureDay,
				})
			}

			guests := make([]Guest, 0, len(invitation.Guests))
			attendingCount := 0
			anyAttending := false
			allergies := make([]string, 0, len(invitation.Guests))
			for i, name := range invitation.Guests {
				guest := Guest{Name: name}
				if i < len(responseGuests) {
					guest = responseGuests[i]
					guest.Name = name
				}
				if guest.Attending {
					attendingCount++
					anyAttending = true
				}
				if guest.Allergies != "" {
					allergies = append(allergies, name+": "+guest.Allergies)
				}
				guests = append(guests, guest)
			}
			accommodation := strings.TrimSpace(r.FormValue("accommodation"))
			if accommodation != "" &&
				accommodation != "at the location" &&
				accommodation != "scout campbase" &&
				accommodation != "I will organise myself" &&
				accommodation != "no accommodation needed" &&
				accommodation != "If you find me place, it will be awsome!" {
				return fmt.Errorf("Choose a valid accommodation response.")
			}
			message := strings.TrimSpace(r.FormValue("message"))
			if len(message) > 1000 {
				return fmt.Errorf("Messages must be 1,000 characters or fewer.")
			}
			response = &RSVP{
				Code:          invitation.Code,
				CoupleName:    invitation.CoupleName,
				Attending:     anyAttending,
				GuestCount:    attendingCount,
				Accommodation: accommodation,
				Allergies:     strings.Join(allergies, "; "),
				Message:       message,
				SubmittedAt:   time.Now(),
				Guests:        guests,
			}
		}
		if err := repo.UpdateInvitation(oldCode, invitation); err != nil {
			return err
		}
		if response == nil {
			return repo.DeleteRSVP(invitation.Code)
		}
		return repo.SaveRSVP(*response)

	case "delete":
		code := normalizeCode(r.FormValue("code"))
		if code == "" {
			return fmt.Errorf("The invitation code is required.")
		}
		return repo.DeleteInvitation(code)

	default:
		return fmt.Errorf("Unknown admin action.")
	}
}

func invitationFromForm(r *http.Request) (Invitation, error) {
	invitation := Invitation{
		Code:       normalizeCode(r.FormValue("code")),
		CoupleName: strings.TrimSpace(r.FormValue("couple_name")),
		Email:      strings.TrimSpace(r.FormValue("email")),
	}
	if invitation.Code == "" || invitation.CoupleName == "" {
		return Invitation{}, fmt.Errorf("Invitation code and name are required.")
	}
	if len(invitation.Code) > 80 || len(invitation.CoupleName) > 200 || len(invitation.Email) > 254 {
		return Invitation{}, fmt.Errorf("Invitation code, name, or email is too long.")
	}
	if invitation.Email != "" {
		address, err := mail.ParseAddress(invitation.Email)
		if err != nil || address.Address != invitation.Email {
			return Invitation{}, fmt.Errorf("Please enter a valid email address.")
		}
	}
	for _, character := range invitation.Code {
		if (character < 'A' || character > 'Z') && (character < '0' || character > '9') && character != '-' {
			return Invitation{}, fmt.Errorf("Invitation codes may contain only letters, numbers, and hyphens.")
		}
	}

	if r.FormValue("action") == "update" {
		for i := 0; ; i++ {
			name, exists := r.Form[fmt.Sprintf("guest_name_%d", i)]
			if !exists {
				break
			}
			guestName := strings.TrimSpace(name[0])
			if guestName != "" {
				invitation.Guests = append(invitation.Guests, guestName)
			}
		}
	}
	for _, guestName := range strings.Split(r.FormValue("new_guests"), "\n") {
		guestName = strings.TrimSpace(guestName)
		if guestName != "" {
			invitation.Guests = append(invitation.Guests, guestName)
		}
	}
	if r.FormValue("action") == "create" {
		invitation.Guests = nil
		for _, guestName := range strings.Split(r.FormValue("guests"), "\n") {
			guestName = strings.TrimSpace(guestName)
			if guestName != "" {
				invitation.Guests = append(invitation.Guests, guestName)
			}
		}
	}
	if len(invitation.Guests) == 0 || len(invitation.Guests) > 20 {
		return Invitation{}, fmt.Errorf("Add between 1 and 20 guests to the invitation.")
	}
	for _, guestName := range invitation.Guests {
		if len(guestName) > 120 {
			return Invitation{}, fmt.Errorf("Guest names must be 120 characters or fewer.")
		}
	}
	return invitation, nil
}

// --------------------------------------------------
// Helpers
// --------------------------------------------------

func isAdmin(r *http.Request) bool {
	cookie, err := r.Cookie("wedding_admin")

	return err == nil &&
		cookie.Value == "authenticated"
}

func getInvitation(
	code string,
) (Invitation, bool) {
	if repo != nil {
		return repo.FindInvitation(code)
	}

	code = normalizeCode(code)

	for _, invitation := range invitations {
		if invitation.Code == code {
			return invitation, true
		}
	}

	return Invitation{}, false
}

func invitationGuestNames(
	invitation Invitation,
) []string {
	result := make([]string, 0, len(invitation.Guests))
	for _, guestName := range invitation.Guests {
		name := strings.TrimSpace(guestName)
		if name != "" {
			result = append(result, name)
		}
	}
	if len(result) > 0 {
		return result
	}

	parts := strings.Split(invitation.CoupleName, "&")
	if len(parts) == 1 {
		parts = strings.Split(invitation.CoupleName, "and")
	}

	result = make([]string, 0, 2)
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name != "" {
			result = append(result, name)
		}
	}

	if len(result) == 0 {
		return []string{invitation.CoupleName}
	}

	return result
}

func normalizeCode(
	code string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(code),
	)
}

func urlQuery(
	value string,
) string {
	return template.URLQueryEscaper(value)
}
