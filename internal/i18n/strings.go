// eduroam-goe-linux — a modified Go port of the eduroam CAT Linux installer.
//
// Based on the eduroam CAT Linux installer (https://github.com/GEANT/CAT),
// developed on behalf of the GÉANT project; copyright GEANT Association /
// GEANT Limited. Original authors: Tomasz Wolniewicz, Michał Gasewicz and
// contributors (see NOTICE).
//
// Modified by Sepehr Rajabi, 2026: ported to Go, with a Bubble Tea terminal
// UI and pluggable network backends. This is not the Original Work.
//
// Licensed under the GÉANT Standard Open Source Software Outward Licence.
// See the LICENSE and NOTICE files for the full licence text and the retained
// copyright and Attribution Notices.

package i18n

// Strings is the message catalogue of one language. Every field must be
// set in every catalogue (enforced by tests). Fields containing format
// verbs must use the same verbs in every language.
type Strings struct {
	// Messages from the original CAT installer.
	Quit                string
	CredentialsPrompt   string
	IncorrectPassword   string
	PasswordsDiffer     string
	EmptyField          string
	InstallFinished     string
	CatDirExists        string // %s: directory
	Continue            string
	P12Title            string
	PlaintextWarning    string
	WrongUsernameFormat string
	WrongRealm          string // %s: realm
	WrongRealmSuffix    string // %s: realm
	UserCertMissing     string
	Wired               string

	// Progress stages.
	StageWelcome     string
	StageEligibility string
	StageBackend     string
	StageWired       string
	StageCredentials string
	StageInstall     string

	// Header and sidebar.
	StepOf      string // %d of %d
	Progress    string
	Summary     string
	Support     string
	CreditLine  string
	KeyNetwork  string
	KeyNetworks string
	KeyMethod   string
	KeyBackend  string
	KeyIdentity string
	KeyWired    string
	WiredDone   string

	// Footer key descriptions.
	HelpQuit       string
	HelpChoose     string
	HelpConfirm    string
	HelpStay       string
	HelpContinue   string
	HelpAnswer     string
	HelpYesNoKeys  string
	HelpSelect     string
	HelpUseBackend string
	HelpMove       string
	HelpNextSubmit string
	HelpSubmit     string
	HelpWait       string
	HelpExit       string
	HelpBack       string
	ShowPassword   string
	HidePassword   string

	// Buttons.
	Yes        string
	No         string
	QuitButton string
	StayButton string

	// Screens.
	QuitTitle        string
	QuitNoChanges    string
	GetStarted       string
	TermsTitle       string
	ExistingConfig   string
	Warning          string
	WriteFile        string
	CertTitle        string
	SelectYour       string // %s: P12Title
	CertFile         string
	TildeHint        string
	CertPassTitle    string
	CertProtected    string
	ImportPassword   string
	CheckingCert     string
	Username         string
	Password         string
	RepeatPassword   string
	PasswordMismatch string
	NoIdentity       string
	UsernameGuide    string
	Example          string // %s: example value
	Installing       string
	Configuring      string // %s: backend name
	Failed           string
	FailedTitle      string
	FailedHint       string // %s: support e-mail
	Detecting        string
	ChooseBackend    string
	StateUnsupported string
	StateUnavailable string
	StateAvailable   string
	NoBackend        string
	DoneTitle        string

	// Screen subtitles and labels of the redesigned TUI.
	WelcomeSubtitle     string // %s: profile name
	EligibilitySubtitle string
	TermsSubtitle       string
	ExistingSubtitle    string
	PlaintextSubtitle   string
	WiredSubtitle       string
	InstallingSubtitle  string
	DoneSubtitle        string
	FailedSubtitle      string
	KeyInstitution      string
	KeyHelp             string
	KeySupport          string
	HelpGuide           string
	BasedOn             string
	Details             string
}

var en = Strings{
	Quit:              "Really quit?",
	CredentialsPrompt: "Please enter your credentials.",
	IncorrectPassword: "incorrect password",
	PasswordsDiffer:   "passwords do not match",
	EmptyField:        "one of the fields was empty",
	InstallFinished:   "Installation successful",
	CatDirExists:      "Directory %s exists; some of its files may be overwritten.",
	Continue:          "Continue?",
	P12Title:          "personal certificate file (p12 or pfx)",
	PlaintextWarning: "This backend writes a configuration file. Be warned that your " +
		"connection password will be saved in this file as clear text.",
	WrongUsernameFormat: "Error: Your username must be of the form 'xxx@institutionID' e.g. 'john@example.net'!",
	WrongRealm:          "Error: your username must be in the form of 'xxx@%s'. Please enter the username in the correct format.",
	WrongRealmSuffix: "Error: your username must be in the form of 'xxx@institutionID' and end with '%s'. " +
		"Please enter the username in the correct format.",
	UserCertMissing: "personal certificate file not found",
	Wired: "Configure eduroam also on the wired Ethernet?\n\nPlease be aware that doing so will " +
		"introduce a connection delay lasting up to 30 sec. when you connect to an open wired network.",

	StageWelcome:     "Welcome",
	StageEligibility: "Eligibility",
	StageBackend:     "Network backend",
	StageWired:       "Wired Ethernet",
	StageCredentials: "Credentials",
	StageInstall:     "Install",

	StepOf:      "Step %d of %d",
	Progress:    "PROGRESS",
	Summary:     "SUMMARY",
	Support:     "SUPPORT",
	CreditLine:  "eduroam CAT · GÉANT project",
	KeyNetwork:  "Network",
	KeyNetworks: "Networks",
	KeyMethod:   "Method",
	KeyBackend:  "Backend",
	KeyIdentity: "Identity",
	KeyWired:    "Wired",
	WiredDone:   "802.1X configured",

	HelpQuit:       "quit",
	HelpChoose:     "choose",
	HelpConfirm:    "confirm",
	HelpStay:       "stay",
	HelpContinue:   "continue",
	HelpAnswer:     "answer",
	HelpYesNoKeys:  "y/n",
	HelpSelect:     "select",
	HelpUseBackend: "use backend",
	HelpMove:       "move",
	HelpNextSubmit: "next/submit",
	HelpSubmit:     "submit",
	HelpWait:       "please wait…",
	HelpExit:       "exit",
	HelpBack:       "back",
	ShowPassword:   "show password",
	HidePassword:   "hide password",

	Yes:        "Yes",
	No:         "No",
	QuitButton: "Quit",
	StayButton: "Stay",

	QuitTitle:        "Quit installer",
	QuitNoChanges:    "No changes have been made to your network configuration yet.",
	GetStarted:       "Get started →",
	TermsTitle:       "Terms of use",
	ExistingConfig:   "Existing configuration",
	Warning:          "WARNING",
	WriteFile:        "Write the file?",
	CertTitle:        "Client certificate",
	SelectYour:       "Select your %s.",
	CertFile:         "Certificate file",
	TildeHint:        "~ is expanded to your home directory",
	CertPassTitle:    "Certificate password",
	CertProtected:    "Your certificate is protected by a password.",
	ImportPassword:   "Import password",
	CheckingCert:     "checking certificate…",
	Username:         "Username",
	Password:         "Password",
	RepeatPassword:   "Repeat password",
	PasswordMismatch: "Passwords do not match",
	NoIdentity:       "Your identity could not be determined from the certificate.",
	UsernameGuide:    "Username format guide",
	Example:          "e.g. %s",
	Installing:       "Installing",
	Configuring:      "Configuring %s…",
	Failed:           "FAILED",
	FailedTitle:      "Installation failed",
	FailedHint:       "Run the installer with --debug for details, or contact %s.",
	Detecting:        "Detecting network management backends…",
	ChooseBackend:    "Choose how eduroam should be configured on this system.",
	StateUnsupported: "unsupported",
	StateUnavailable: "unavailable",
	StateAvailable:   "available",
	NoBackend:        "No usable backend found.",
	DoneTitle:        "Done",

	WelcomeSubtitle:     "This installer sets up eduroam on this computer for %s.",
	EligibilitySubtitle: "Make sure this installer is meant for you.",
	TermsSubtitle:       "Read and accept the terms of use.",
	ExistingSubtitle:    "Files from a previous installation were found.",
	PlaintextSubtitle:   "This backend stores your password in a file.",
	WiredSubtitle:       "eduroam can also be used on wired connections.",
	InstallingSubtitle:  "This only takes a few seconds.",
	DoneSubtitle:        "Your eduroam configuration has been installed.",
	FailedSubtitle:      "The configuration could not be installed.",
	KeyInstitution:      "Institution",
	KeyHelp:             "Help",
	KeySupport:          "Support",
	HelpGuide:           "eduroam guide",
	BasedOn:             "Based on eduroam CAT by the GÉANT project.",
	Details:             "DETAILS",
}

var de = Strings{
	Quit:              "Wirklich beenden?",
	CredentialsPrompt: "Bitte geben Sie Ihre Zugangsdaten ein.",
	IncorrectPassword: "falsches Passwort",
	PasswordsDiffer:   "die Passwörter stimmen nicht überein",
	EmptyField:        "eines der Felder ist leer",
	InstallFinished:   "Installation erfolgreich",
	CatDirExists:      "Das Verzeichnis %s existiert bereits; einige der darin enthaltenen Dateien werden möglicherweise überschrieben.",
	Continue:          "Fortfahren?",
	P12Title:          "persönliche Zertifikatsdatei (p12 oder pfx)",
	PlaintextWarning: "Dieses Backend schreibt eine Konfigurationsdatei. Beachten Sie, dass Ihr " +
		"Verbindungspasswort darin im Klartext gespeichert wird.",
	WrongUsernameFormat: "Fehler: Ihr Benutzername muss die Form 'xxx@institutionID' haben, z. B. 'john@example.net'!",
	WrongRealm:          "Fehler: Ihr Benutzername muss die Form 'xxx@%s' haben. Bitte geben Sie den Benutzernamen im richtigen Format ein.",
	WrongRealmSuffix: "Fehler: Ihr Benutzername muss die Form 'xxx@institutionID' haben und auf '%s' enden. " +
		"Bitte geben Sie den Benutzernamen im richtigen Format ein.",
	UserCertMissing: "persönliche Zertifikatsdatei nicht gefunden",
	Wired: "eduroam auch für kabelgebundenes Ethernet einrichten?\n\nBitte beachten Sie, dass sich dadurch " +
		"der Verbindungsaufbau in offenen kabelgebundenen Netzen um bis zu 30 Sekunden verzögern kann.",

	StageWelcome:     "Willkommen",
	StageEligibility: "Berechtigung",
	StageBackend:     "Netzwerk-Backend",
	StageWired:       "Kabelgebundenes LAN",
	StageCredentials: "Zugangsdaten",
	StageInstall:     "Installation",

	StepOf:      "Schritt %d von %d",
	Progress:    "FORTSCHRITT",
	Summary:     "ÜBERSICHT",
	Support:     "SUPPORT",
	CreditLine:  "eduroam CAT · GÉANT-Projekt",
	KeyNetwork:  "Netzwerk",
	KeyNetworks: "Netzwerke",
	KeyMethod:   "Methode",
	KeyBackend:  "Backend",
	KeyIdentity: "Identität",
	KeyWired:    "LAN",
	WiredDone:   "802.1X eingerichtet",

	HelpQuit:       "beenden",
	HelpChoose:     "wählen",
	HelpConfirm:    "bestätigen",
	HelpStay:       "bleiben",
	HelpContinue:   "weiter",
	HelpAnswer:     "antworten",
	HelpYesNoKeys:  "j/n",
	HelpSelect:     "auswählen",
	HelpUseBackend: "Backend verwenden",
	HelpMove:       "wechseln",
	HelpNextSubmit: "weiter/absenden",
	HelpSubmit:     "absenden",
	HelpWait:       "bitte warten…",
	HelpExit:       "beenden",
	HelpBack:       "zurück",
	ShowPassword:   "Passwort zeigen",
	HidePassword:   "Passwort verbergen",

	Yes:        "Ja",
	No:         "Nein",
	QuitButton: "Beenden",
	StayButton: "Bleiben",

	QuitTitle:        "Installation abbrechen",
	QuitNoChanges:    "An Ihrer Netzwerkkonfiguration wurde noch nichts geändert.",
	GetStarted:       "Los geht's →",
	TermsTitle:       "Nutzungsbedingungen",
	ExistingConfig:   "Vorhandene Konfiguration",
	Warning:          "WARNUNG",
	WriteFile:        "Datei schreiben?",
	CertTitle:        "Client-Zertifikat",
	SelectYour:       "Wählen Sie Ihre %s.",
	CertFile:         "Zertifikatsdatei",
	TildeHint:        "~ steht für Ihr Home-Verzeichnis",
	CertPassTitle:    "Zertifikatspasswort",
	CertProtected:    "Ihr Zertifikat ist durch ein Passwort geschützt.",
	ImportPassword:   "Import-Passwort",
	CheckingCert:     "Zertifikat wird geprüft…",
	Username:         "Benutzername",
	Password:         "Passwort",
	RepeatPassword:   "Passwort wiederholen",
	PasswordMismatch: "Die Passwörter stimmen nicht überein",
	NoIdentity:       "Ihre Identität konnte nicht aus dem Zertifikat ermittelt werden.",
	UsernameGuide:    "Hinweise zum Format des Benutzernamens",
	Example:          "z. B. %s",
	Installing:       "Installation läuft",
	Configuring:      "%s wird eingerichtet…",
	Failed:           "FEHLGESCHLAGEN",
	FailedTitle:      "Installation fehlgeschlagen",
	FailedHint:       "Starten Sie das Installationsprogramm mit --debug für Details, oder wenden Sie sich an %s.",
	Detecting:        "Netzwerkverwaltungs-Backends werden erkannt…",
	ChooseBackend:    "Wählen Sie, wie eduroam auf diesem System eingerichtet werden soll.",
	StateUnsupported: "nicht unterstützt",
	StateUnavailable: "nicht verfügbar",
	StateAvailable:   "verfügbar",
	NoBackend:        "Kein nutzbares Backend gefunden.",
	DoneTitle:        "Fertig",

	WelcomeSubtitle:     "Dieses Programm richtet eduroam für %s auf diesem Computer ein.",
	EligibilitySubtitle: "Prüfen Sie, ob dieses Installationsprogramm für Sie bestimmt ist.",
	TermsSubtitle:       "Lesen und akzeptieren Sie die Nutzungsbedingungen.",
	ExistingSubtitle:    "Dateien einer früheren Installation wurden gefunden.",
	PlaintextSubtitle:   "Dieses Backend speichert Ihr Passwort in einer Datei.",
	WiredSubtitle:       "eduroam kann auch für kabelgebundene Verbindungen genutzt werden.",
	InstallingSubtitle:  "Das dauert nur wenige Sekunden.",
	DoneSubtitle:        "Ihre eduroam-Konfiguration wurde installiert.",
	FailedSubtitle:      "Die Konfiguration konnte nicht installiert werden.",
	KeyInstitution:      "Einrichtung",
	KeyHelp:             "Hilfe",
	KeySupport:          "Support",
	HelpGuide:           "eduroam-Anleitung",
	BasedOn:             "Basiert auf eduroam CAT des GÉANT-Projekts.",
	Details:             "DETAILS",
}
