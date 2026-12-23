package main

import (
	"net"
	"strings"
)

type Language string

const (
	languageEnglish Language = "en"
	languageCzech   Language = "cs"
	languageGerman  Language = "de"
)

const (
	errorInvalidInvitation = "invalid_invitation"
	errorAllergies         = "allergies"
	errorArrival           = "arrival"
	errorDeparture         = "departure"
	errorAccommodation     = "accommodation"
	errorInvitationEmail   = "invitation_email"
	errorMessage           = "message"
	errorSave              = "save"
)

type Translation struct {
	LogoAlt                  string
	WeddingNav               string
	MapTitle                 string
	LandingTitle             string
	RSVPTitle                string
	SuccessTitle             string
	Welcome                  string
	GettingMarried           string
	LandingIntro             string
	InvitationCode           string
	OpenInvitation           string
	CodeHint                 string
	ExploreDetails           string
	InvalidInvitation        string
	DateRange                string
	WeekendTitle             string
	WeekendIntro             string
	WeekendIntroSingle       string
	AddCalendar              string
	CalendarTitle            string
	CalendarDescription      string
	NavWeekend               string
	NavLocation              string
	NavDetails               string
	NavRSVP                  string
	Plan                     string
	FridayDate               string
	SaturdayDate             string
	SundayDate               string
	Arrival                  string
	FridayDescription        string
	Ceremony                 string
	SaturdayDescription      string
	Departure                string
	SundayDescription        string
	FindUs                   string
	Location                 string
	Country                  string
	GoogleMaps               string
	FewDetails               string
	GettingThere             string
	ParkingDescription       string
	BusDescription           string
	BusTimetable             string
	BusTimetableURL          string
	Accommodation            string
	AccommodationDescription string
	Witnesses                string
	WitnessNames             string
	WitnessContactName       string
	WitnessEmail             string
	BringWith                string
	BringDescription         string
	Invited                  string
	InvitedSingle            string
	GreetingPrefix           string
	GreetingSinglePrefix     string
	GreetingSuffix           string
	ReservedSingle           string
	ReservedMultiple         string
	GuestJoinPrompt          string
	GuestJoinPromptSingle    string
	Coming                   string
	ArrivalDay               string
	DepartureDay             string
	InvitationEmail          string
	InvitationEmailOptional  string
	Friday                   string
	Saturday                 string
	Sunday                   string
	Allergies                string
	AllergyPlaceholder       string
	AccommodationVenue       string
	AccommodationCamp        string
	AccommodationOwn         string
	AccommodationNone        string
	RSVPHeading              string
	MessageLabel             string
	Optional                 string
	MessagePlaceholder       string
	UpdateRSVP               string
	SendRSVP                 string
	InvitationLabel          string
	ErrorAllergies           string
	ErrorArrival             string
	ErrorDeparture           string
	ErrorAccommodation       string
	ErrorInvitationEmail     string
	ErrorMessage             string
	ErrorSave                string
	RSVPReceived             string
	ThankYouCouple           string
	ThankYou                 string
	AttendingSuccess         string
	DeclinedSuccess          string
	EditRSVP                 string
}

func languageForHost(host string) Language {
	if hostname, _, err := net.SplitHostPort(host); err == nil {
		host = hostname
	}

	host = strings.TrimSuffix(strings.ToLower(host), ".")
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return languageEnglish
	}

	switch labels[0] {
	case "cs", "cz":
		return languageCzech
	case "de":
		return languageGerman
	case "en":
		return languageEnglish
	default:
		return languageEnglish
	}
}

func translationsFor(language Language) Translation {
	if translation, ok := translations[language]; ok {
		return translation
	}
	return translations[languageEnglish]
}

func greetingName(name string, language Language) string {
	if language == languageCzech && strings.HasSuffix(name, "a") {
		return strings.TrimSuffix(name, "a") + "o"
	}
	return name
}

func guestNameList(names []string, language Language) string {
	if len(names) < 2 {
		if len(names) == 1 {
			return names[0]
		}
		return ""
	}

	conjunction := "and"
	if language == languageCzech {
		conjunction = "a"
	} else if language == languageGerman {
		conjunction = "und"
	}

	if len(names) == 2 {
		return names[0] + " " + conjunction + " " + names[1]
	}

	prefix := strings.Join(names[:len(names)-1], ", ")
	if language == languageEnglish {
		prefix += ","
	}
	return prefix + " " + conjunction + " " + names[len(names)-1]
}

var translations = map[Language]Translation{
	languageEnglish: {
		LogoAlt:                  "Animated Luky and Lelaina wedding logo",
		WeddingNav:               "Wedding information",
		MapTitle:                 "Map to Statek Újezd u Plánice",
		LandingTitle:             "Luky & Lelaina · Wedding",
		RSVPTitle:                "RSVP · Luky & Lelaina",
		SuccessTitle:             "RSVP received · Wedding",
		Welcome:                  "Welcome to our wedding",
		GettingMarried:           "We're getting married",
		LandingIntro:             "We'd love to celebrate this special day with you. Enter the unique code from your invitation to RSVP.",
		InvitationCode:           "Invitation code",
		OpenInvitation:           "Open my invitation",
		CodeHint:                 "Your code can be found on your invitation.",
		ExploreDetails:           "Explore the wedding details",
		InvalidInvitation:        "That invitation code was not found. Please check the code and try again.",
		DateRange:                "27–29 August 2027",
		WeekendTitle:             "A weekend together",
		WeekendIntro:             "We’ll have the venue from Friday to Sunday—plenty of time to settle in, catch up, and enjoy the weekend.",
		WeekendIntroSingle:       "We’ll have the venue from Friday to Sunday—plenty of time to settle in, catch up, and enjoy the weekend.",
		AddCalendar:              "Add to calendar",
		CalendarTitle:            "Luky and Lelaina's Wedding",
		CalendarDescription:      "Ceremony at 11:00 local time.",
		NavWeekend:               "The weekend",
		NavLocation:              "Location",
		NavDetails:               "Good to know",
		NavRSVP:                  "RSVP",
		Plan:                     "The plan",
		FridayDate:               "Friday · 27 August",
		SaturdayDate:             "Saturday · 28 August",
		SundayDate:               "Sunday · 29 August",
		Arrival:                  "Preparation day",
		FridayDescription:        "Arrive from 10:00, help us with the decorating, and grill together in the evening.",
		Ceremony:                 "Ceremony day",
		SaturdayDescription:      "Breakfast is available, followed by finishing touches and getting ready for the ceremony. After a delicious meal, the party begins.",
		Departure:                "A slow Sunday",
		SundayDescription:        "Get some sleep, enjoy the rest of the food, and slowly leave around 12:00.",
		FindUs:                   "Find us",
		Location:                 "The location",
		Country:                  "Czech Republic",
		GoogleMaps:               "Open in Google Maps",
		FewDetails:               "A few details",
		GettingThere:             "Getting there",
		ParkingDescription:       "On-site parking is in the field behind the venue.",
		BusDescription:           "You can also take bus 921 from Klatovy to Újezd u Plánice.",
		BusTimetable:             "Check bus times",
		BusTimetableURL:          "https://idos.cz/en/vlakyautobusymhdvse/spojeni/vysledky/?f=Klatovy&fc=1&t=%C3%9Ajezd%20u%20Pl%C3%A1nice&tc=1",
		Accommodation:            "Accommodation",
		AccommodationDescription: "We have a sleepover option for every guest. One option is directly at the venue and is reserved for the bride, groom, and close family. The other is a few houses away, with simple bunk beds at a scout campbase (sleeping bag needed).",
		Witnesses:                "Questions, ideas, or games?",
		WitnessNames:             "Questions about the wedding, program, or game ideas? Contact our witness.",
		WitnessContactName:       "Honzí",
		WitnessEmail:             "honzi@example.com",
		BringWith:                "Pack for the weekend",
		BringDescription:         "A swimming suit, comfortable shoes for walking on grass, a bottle of wine you enjoy, and plenty of good mood. Your presence is the best present - if you would like to contribute, a money gift is warmly welcomed.",
		Invited:                  "Come celebrate with us",
		InvitedSingle:            "Come celebrate with us",
		GreetingPrefix:           "Dear",
		GreetingSinglePrefix:     "Dear",
		GreetingSuffix:           ",",
		ReservedSingle:           "We’ve saved a place for you.",
		ReservedMultiple:         "We’ve saved a place for each of you.",
		GuestJoinPrompt:          "Let us know who can join us.",
		GuestJoinPromptSingle:    "Let us know if you can join us.",
		Coming:                   "Coming",
		ArrivalDay:               "Arrival day",
		DepartureDay:             "Departure day",
		InvitationEmail:          "E-mail",
		InvitationEmailOptional:  "(optional)",
		Friday:                   "Friday",
		Saturday:                 "Saturday",
		Sunday:                   "Sunday",
		Allergies:                "Allergies or dietary needs",
		AllergyPlaceholder:       "e.g. nuts, gluten...",
		AccommodationVenue:       "At the location",
		AccommodationCamp:        "At the scout campbase",
		AccommodationOwn:         "I'll arrange my own accommodation",
		AccommodationNone:        "No accommodation needed",
		RSVPHeading:              "RSVP",
		MessageLabel:             "A message for us",
		Optional:                 "(optional)",
		MessagePlaceholder:       "Leave us a little note...",
		UpdateRSVP:               "Update my RSVP",
		SendRSVP:                 "Send my RSVP",
		InvitationLabel:          "Invitation:",
		ErrorAllergies:           "Please keep each guest's allergy note reasonably short.",
		ErrorArrival:             "Please choose whether each attending guest will arrive on Friday or Saturday.",
		ErrorDeparture:           "Please choose a departure day for each attending guest.",
		ErrorAccommodation:       "Please tell us how you would like to handle accommodation.",
		ErrorInvitationEmail:     "Please enter a valid email address.",
		ErrorMessage:             "Please keep your message reasonably short.",
		ErrorSave:                "There was a problem saving your RSVP. Please try again.",
		RSVPReceived:             "RSVP received",
		ThankYouCouple:           "Thank you, %s!",
		ThankYou:                 "Thank you!",
		AttendingSuccess:         "We're so happy you'll be joining us. Your RSVP has been saved.",
		DeclinedSuccess:          "We're sorry you won't be able to make it, but thank you for letting us know.",
		EditRSVP:                 "Edit my RSVP",
	},
	languageCzech: {
		LogoAlt:                  "Animované svatební logo Lukyho a Lelainy",
		WeddingNav:               "Informace o svatbě",
		MapTitle:                 "Mapa ke Statku Újezd u Plánice",
		LandingTitle:             "Luky & Lelaina · Svatba",
		RSVPTitle:                "Potvrzení účasti · Luky & Lelaina",
		SuccessTitle:             "Odpověď přijata · Svatba",
		Welcome:                  "Vítejte na naší svatbě",
		GettingMarried:           "Bereme se",
		LandingIntro:             "Budeme rádi, když s námi oslavíte tento výjimečný den. Pro potvrzení účasti zadejte jedinečný kód z pozvánky.",
		InvitationCode:           "Kód z pozvánky",
		OpenInvitation:           "Otevřít pozvánku",
		CodeHint:                 "Kód najdete ve své pozvánce.",
		ExploreDetails:           "Podrobnosti o svatbě",
		InvalidInvitation:        "Tento kód pozvánky se nepodařilo najít. Zkontrolujte ho prosím.",
		DateRange:                "27.–29. srpna 2027",
		WeekendTitle:             "Společný víkend",
		WeekendIntro:             "Statek budeme mít od pátku do neděle – dost času se zabydlet, popovídat si a užít si společný víkend.",
		WeekendIntroSingle:       "Statek budeme mít od pátku do neděle – dost času se zabydlet, popovídat si a užít si společný víkend.",
		AddCalendar:              "Přidat do kalendáře",
		CalendarTitle:            "Svatba Lukyho a Lelainy",
		CalendarDescription:      "Obřad začíná v 11:00 místního času.",
		NavWeekend:               "Víkend",
		NavLocation:              "Místo",
		NavDetails:               "Praktické informace",
		NavRSVP:                  "Účast",
		Plan:                     "Program",
		FridayDate:               "Pátek · 27. srpna",
		SaturdayDate:             "Sobota · 28. srpna",
		SundayDate:               "Neděle · 29. srpna",
		Arrival:                  "Den příprav",
		FridayDescription:        "Přijeďte od 10:00, pomozte nám s dekorací a večer grilovat.",
		Ceremony:                 "Den obřadu",
		SaturdayDescription:      "Snídaně bude k dispozici, poté dokončíme dekoraci a připravíme se na obřad. Po dobrém jídle začne oslava.",
		Departure:                "Pomalejší neděle",
		SundayDescription:        "Vyspěte se, dojezte zbytky jídla a v klidu odjeďte kolem 12:00.",
		FindUs:                   "Kde nás najdete",
		Location:                 "Místo konání",
		Country:                  "Česká republika",
		GoogleMaps:               "Otevřít v Mapách Google",
		FewDetails:               "Praktické informace",
		GettingThere:             "Jak se k nám dostat",
		ParkingDescription:       "Parkovat lze na louce za statkem.",
		BusDescription:           "Z Klatov můžete jet také autobusem 921 do Újezdu u Plánice.",
		BusTimetable:             "Jízdní řády autobusů",
		BusTimetableURL:          "https://idos.cz/vlakyautobusymhdvse/spojeni/vysledky/?f=Klatovy&fc=1&t=%C3%9Ajezd%20u%20Pl%C3%A1nice&tc=1",
		Accommodation:            "Ubytování",
		AccommodationDescription: "Pro každého hosta máme možnost přenocování. Jedna je přímo na místě konání a je vyhrazena pro nevěstu, ženicha a blízkou rodinu. Druhá je několik domů dál a nabízí jednoduché palandy na skautské základně (spacák s sebou).",
		Witnesses:                "Otázky, nápady nebo hry?",
		WitnessNames:             "Máte dotaz ke svatbě, programu nebo nápad na hry? Kontaktujte našeho svědka.",
		WitnessContactName:       "Honzí",
		WitnessEmail:             "honzi@example.com",
		BringWith:                "Co si vzít s sebou",
		BringDescription:         "Plavky, pohodlné boty do trávy, láhev vína, které máte rádi, a dobrou náladu. Vaše přítomnost je ten nejlepší dárek - pokud nám chcete přispět, uvítáme raději peněžní dar.",
		Invited:                  "Přijďte s námi oslavit naši svatbu",
		InvitedSingle:            "Přijď s námi oslavit naši svatbu",
		GreetingPrefix:           "Milí",
		GreetingSinglePrefix:     "Milá",
		GreetingSuffix:           "!",
		ReservedSingle:           "Máme pro tebe připravené místo.",
		ReservedMultiple:         "Pro každého z vás máme připravené místo.",
		GuestJoinPrompt:          "Dejte nám vědět, kdo se může přidat.",
		GuestJoinPromptSingle:    "Dej nám vědět, jestli se můžeš přidat.",
		Coming:                   "Dorazím",
		ArrivalDay:               "Den příjezdu",
		DepartureDay:             "Den odjezdu",
		InvitationEmail:          "E-mail",
		InvitationEmailOptional:  "(nepovinné)",
		Friday:                   "Pátek",
		Saturday:                 "Sobota",
		Sunday:                   "Neděle",
		Allergies:                "Alergie a stravovací omezení",
		AllergyPlaceholder:       "např. ořechy, lepek...",
		AccommodationVenue:       "Přímo na místě",
		AccommodationCamp:        "Na skautské základně",
		AccommodationOwn:         "Ubytování si zařídím sám/sama",
		AccommodationNone:        "Ubytování nepotřebuji",
		RSVPHeading:              "Potvrzení účasti",
		MessageLabel:             "Vzkaz pro nás",
		Optional:                 "(nepovinné)",
		MessagePlaceholder:       "Napište nám pár slov...",
		UpdateRSVP:               "Aktualizovat odpověď",
		SendRSVP:                 "Odeslat odpověď",
		InvitationLabel:          "Pozvánka:",
		ErrorAllergies:           "Prosíme o stručný popis stravovacích požadavků každého hosta.",
		ErrorArrival:             "Vyberte prosím, zda každý host přijede v pátek, nebo v sobotu.",
		ErrorDeparture:           "Vyberte prosím den odjezdu pro každého zúčastněného hosta.",
		ErrorAccommodation:       "Prosíme, vyberte, jak chcete řešit ubytování.",
		ErrorInvitationEmail:     "Zadejte prosím platnou e-mailovou adresu.",
		ErrorMessage:             "Prosíme, zkraťte svou zprávu.",
		ErrorSave:                "Odpověď se nepodařilo uložit. Zkuste to prosím znovu.",
		RSVPReceived:             "Odpověď přijata",
		ThankYouCouple:           "Děkujeme, %s!",
		ThankYou:                 "Děkujeme!",
		AttendingSuccess:         "Máme radost, že se k nám přidáte. Vaši odpověď jsme uložili.",
		DeclinedSuccess:          "Mrzí nás, že se nemůžete zúčastnit. Děkujeme, že jste nám dali vědět.",
		EditRSVP:                 "Upravit odpověď",
	},
	languageGerman: {
		LogoAlt:                  "Animiertes Hochzeitslogo von Luky und Lelaina",
		WeddingNav:               "Hochzeitsinformationen",
		MapTitle:                 "Karte zum Statek Újezd u Plánice",
		LandingTitle:             "Luky & Lelaina · Hochzeit",
		RSVPTitle:                "Rückmeldung · Luky & Lelaina",
		SuccessTitle:             "Rückmeldung erhalten · Hochzeit",
		Welcome:                  "Willkommen zu unserer Hochzeit",
		GettingMarried:           "Wir heiraten",
		LandingIntro:             "Wir würden diesen besonderen Tag gern mit euch feiern. Gebt den persönlichen Code aus eurer Einladung ein, um zu- oder abzusagen.",
		InvitationCode:           "Einladungscode",
		OpenInvitation:           "Einladung öffnen",
		CodeHint:                 "Den Code findet ihr auf eurer Einladung.",
		ExploreDetails:           "Hochzeitsdetails ansehen",
		InvalidInvitation:        "Dieser Einladungscode wurde nicht gefunden. Bitte überprüft den Code.",
		DateRange:                "27.–29. August 2027",
		WeekendTitle:             "Ein Wochenende zusammen",
		WeekendIntro:             "Wir haben die Location von Freitag bis Sonntag für uns – genug Zeit, um anzukommen, uns einzurichten und das Wochenende zu genießen.",
		WeekendIntroSingle:       "Wir haben die Location von Freitag bis Sonntag für uns – genug Zeit, um anzukommen, uns einzurichten und das Wochenende zu genießen.",
		AddCalendar:              "Zum Kalender hinzufügen",
		CalendarTitle:            "Hochzeit von Luky und Lelaina",
		CalendarDescription:      "Die Trauung beginnt um 11:00 Uhr Ortszeit.",
		NavWeekend:               "Wochenende",
		NavLocation:              "Ort",
		NavDetails:               "Gut zu wissen",
		NavRSVP:                  "Rückmeldung",
		Plan:                     "Der Ablauf",
		FridayDate:               "Freitag · 27. August",
		SaturdayDate:             "Samstag · 28. August",
		SundayDate:               "Sonntag · 29. August",
		Arrival:                  "Vorbereitungstag",
		FridayDescription:        "Kommt ab 10:00 Uhr, helft uns beim Dekorieren und grillt am Abend mit uns.",
		Ceremony:                 "Trautag",
		SaturdayDescription:      "Frühstück steht bereit, danach folgen letzte Feinschliffe und die Vorbereitung auf die Trauung. Nach einem leckeren Essen beginnt die Feier.",
		Departure:                "Ein gemütlicher Sonntag",
		SundayDescription:        "Schlaft euch aus, esst die restlichen Speisen auf und reist gegen 12:00 Uhr entspannt ab.",
		FindUs:                   "Hier findet ihr uns",
		Location:                 "Der Ort",
		Country:                  "Tschechien",
		GoogleMaps:               "In Google Maps öffnen",
		FewDetails:               "Gut zu wissen",
		GettingThere:             "Anreise",
		ParkingDescription:       "Parkplätze gibt es auf der Wiese hinter der Location.",
		BusDescription:           "Von Klatovy aus könnt ihr auch den Bus 921 nach Újezd u Plánice nehmen.",
		BusTimetable:             "Busfahrplan ansehen",
		BusTimetableURL:          "https://idos.cz/de/vlakyautobusymhdvse/spojeni/vysledky/?f=Klatovy&fc=1&t=%C3%9Ajezd%20u%20Pl%C3%A1nice&tc=1",
		Accommodation:            "Unterkunft",
		AccommodationDescription: "Für jeden Gast gibt es eine Übernachtungsmöglichkeit. Eine davon ist direkt am Veranstaltungsort und ist für Braut, Bräutigam und die nahe Familie reserviert. Die andere liegt einige Häuser weiter und bietet einfache Stockbetten auf einem Pfadfinderlager (Schlafsack erforderlich).",
		Witnesses:                "Fragen, Ideen oder Spiele?",
		WitnessNames:             "Fragen zur Hochzeit, zum Programm oder Ideen für Spiele? Kontaktiert unsere Trauzeugin.",
		WitnessContactName:       "Anna",
		WitnessEmail:             "anna@example.com",
		BringWith:                "Was ihr mitbringen solltet",
		BringDescription:         "Badesachen, bequeme Schuhe für die Wiese, eine Flasche Wein, die euch schmeckt, und gute Laune. Eure Anwesenheit ist das schönste Geschenk - wer uns etwas schenken möchte, darf sich gern mit einem Geldgeschenk beteiligen.",
		Invited:                  "Feiert mit uns unsere Hochzeit",
		InvitedSingle:            "Feiere mit uns unsere Hochzeit",
		GreetingPrefix:           "Liebe",
		GreetingSinglePrefix:     "Liebe",
		GreetingSuffix:           ",",
		ReservedSingle:           "Wir haben einen Platz für dich reserviert.",
		ReservedMultiple:         "Wir haben für euch alle einen Platz vorgesehen.",
		GuestJoinPrompt:          "Gebt uns Bescheid, wer mit uns feiern kann.",
		GuestJoinPromptSingle:    "Sag uns Bescheid, ob du mit uns feiern kannst.",
		Coming:                   "Ich komme",
		ArrivalDay:               "Anreisetag",
		DepartureDay:             "Abreisetag",
		InvitationEmail:          "E-mail",
		InvitationEmailOptional:  "(optional)",
		Friday:                   "Freitag",
		Saturday:                 "Samstag",
		Sunday:                   "Sonntag",
		Allergies:                "Allergien oder Ernährungswünsche",
		AllergyPlaceholder:       "z. B. Nüsse, Gluten ...",
		AccommodationVenue:       "Direkt am Veranstaltungsort",
		AccommodationCamp:        "Auf dem Pfadfinderlager",
		AccommodationOwn:         "Ich kümmere mich selbst um eine Unterkunft",
		AccommodationNone:        "Keine Unterkunft nötig",
		RSVPHeading:              "Rückmeldung",
		MessageLabel:             "Eine Nachricht an uns",
		Optional:                 "(optional)",
		MessagePlaceholder:       "Hinterlasst uns eine kleine Nachricht ...",
		UpdateRSVP:               "Rückmeldung aktualisieren",
		SendRSVP:                 "Rückmeldung senden",
		InvitationLabel:          "Einladung:",
		ErrorAllergies:           "Bitte haltet die Angaben zu Allergien und Ernährungswünschen kurz.",
		ErrorArrival:             "Bitte wählt aus, ob jeder teilnehmende Gast am Freitag oder Samstag anreist.",
		ErrorDeparture:           "Bitte wählt einen Abreisetag für jeden teilnehmenden Gast.",
		ErrorAccommodation:       "Bitte gebt an, wie ihr die Unterkunft organisieren möchtet.",
		ErrorInvitationEmail:     "Bitte gebt eine gültige E-Mail-Adresse ein.",
		ErrorMessage:             "Bitte haltet eure Nachricht kurz.",
		ErrorSave:                "Eure Rückmeldung konnte nicht gespeichert werden. Bitte versucht es erneut.",
		RSVPReceived:             "Rückmeldung erhalten",
		ThankYouCouple:           "Vielen Dank, %s!",
		ThankYou:                 "Vielen Dank!",
		AttendingSuccess:         "Wie schön, dass ihr dabei seid. Eure Rückmeldung wurde gespeichert.",
		DeclinedSuccess:          "Schade, dass ihr nicht dabei sein könnt. Danke, dass ihr Bescheid gegeben habt.",
		EditRSVP:                 "Rückmeldung bearbeiten",
	},
}
