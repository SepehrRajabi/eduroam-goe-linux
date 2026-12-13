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

// Command eduroam-installer configures eduroam for the University of
// Göttingen on Linux. It is a Go port of the eduroam CAT Python installer
// with pluggable network management backends and a terminal UI.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/SepehrRajabi/eduroam-goe-linux/internal/backend"
	_ "github.com/SepehrRajabi/eduroam-goe-linux/internal/backend/iwd"
	_ "github.com/SepehrRajabi/eduroam-goe-linux/internal/backend/networkmanager"
	_ "github.com/SepehrRajabi/eduroam-goe-linux/internal/backend/wpasupplicant"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/cacert"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/creds"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/i18n"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/profile"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/store"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/sysinfo"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/tui"
)

type options struct {
	debug     bool
	username  string
	password  string
	silent    bool
	pfxFile   string
	backendID string
	wpaConf   bool
	iwdConf   bool
	wired     bool
	list      bool
	about     bool
	caFile    string
	checkCA   bool
	langFlag  string
	// lang is the resolved interface language (--lang, else the locale).
	lang i18n.Lang
}

// version is set at release build time via
// -ldflags "-X main.version=<tag>".
var version = "dev"

var (
	// errAborted is returned when the user quits the TUI before installing.
	errAborted = errors.New("aborted")
	// errCAMismatch is returned by --check-ca when the published CA differs.
	errCAMismatch = errors.New("the CA in use differs from the published CA")
)

const aboutText = `eduroam-goe-linux - eduroam installer for the University of Göttingen

A modified Go port of the eduroam CAT Linux installer
(https://github.com/GEANT/CAT), developed on behalf of the GÉANT project.

Original authors:
    Tomasz Wolniewicz
    Michał Gasewicz (Network Manager support)
Original contributors:
    Steffen Klemer, ikreb7, Dimitri Papadopoulos Orfanos, sdasda7777,
    Matt Jolly, Benoit LE TEXIER, jmontes

Go port and modifications: Sepehr Rajabi, 2026.
Not endorsed by GÉANT or the original authors.

Licensed under the GÉANT Standard Open Source Software Outward Licence.
See LICENSE and NOTICE at https://github.com/SepehrRajabi/eduroam-goe-linux
`

func newRootCmd() *cobra.Command {
	var o options
	ids := make([]string, 0)
	for _, b := range backend.All() {
		ids = append(ids, b.Info().ID)
	}
	cmd := &cobra.Command{
		Use:   "eduroam-installer",
		Short: "Configure eduroam for the University of Göttingen on Linux",
		Long: `eduroam-installer configures eduroam for the University of Göttingen.
Without flags it starts an interactive terminal UI; use --silent for a
non-interactive installation.`,
		Example: `  eduroam-installer                                     # interactive TUI
  eduroam-installer --list-backends                     # show detected backends
  eduroam-installer -s -u max@uni-goettingen.de -p 'secret'
  eduroam-installer --check-ca                          # compare with the published CA
  eduroam-installer --ca-file ./eduroamCA.pem           # use another CA file`,
		Args:          cobra.NoArgs,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if o.about {
				fmt.Fprintf(cmd.OutOrStdout(), "Version: %s\n\n%s", version, aboutText)
				return nil
			}
			if o.langFlag != "" {
				l, err := i18n.Parse(o.langFlag)
				if err != nil {
					return fmt.Errorf("--lang: %w", err)
				}
				o.lang = l
			} else {
				o.lang = i18n.Detect()
			}
			switch {
			case o.wpaConf:
				o.backendID = "wpa_supplicant"
			case o.iwdConf:
				o.backendID = "iwd"
			}
			return run(cmd.Context(), cmd.OutOrStdout(), o)
		},
	}
	cmd.SetVersionTemplate("eduroam-installer {{.Version}}\n")
	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return fmt.Errorf("%w\nRun '%s --help' for usage", err, c.CommandPath())
	})

	f := cmd.Flags()
	f.SortFlags = false
	f.BoolVarP(&o.silent, "silent", "s", false, "non-interactive installation (no TUI)")
	f.StringVarP(&o.username, "username", "u", "", "set the username; use together with --password and --silent")
	f.StringVarP(&o.password, "password", "p", "", "set the password; use together with --username and --silent")
	f.StringVar(&o.pfxFile, "pfxfile", "", "path to the user certificate file (EAP-TLS profiles)")
	f.StringVar(&o.backendID, "backend", "", "network backend to use: "+strings.Join(ids, ", "))
	f.BoolVar(&o.wpaConf, "wpa_conf", false, "same as --backend wpa_supplicant")
	f.BoolVar(&o.iwdConf, "iwd_conf", false, "same as --backend iwd")
	f.BoolVar(&o.wired, "wired", false, "silent mode: also configure wired 802.1X (if supported)")
	f.StringVar(&o.caFile, "ca-file", "", "trust the CA certificate(s) in this PEM file instead of the built-in GWDG eduroam CA")
	f.BoolVar(&o.checkCA, "check-ca", false, "compare the CA in use with the one GWDG publishes, then exit (exit status 1 if they differ)")
	f.BoolVar(&o.list, "list-backends", false, "probe and list backends, then exit")
	f.BoolVarP(&o.debug, "debug", "d", false, "write debug output (to eduroam-installer-debug.log in TUI mode)")
	f.StringVarP(&o.langFlag, "lang", "l", "", "interface language: en or de (default: from LC_ALL/LC_MESSAGES/LANG; ctrl+l switches it in the TUI)")
	f.BoolVar(&o.about, "about", false, "show credits and licence information, then exit")

	cmd.MarkFlagsMutuallyExclusive("backend", "wpa_conf", "iwd_conf")
	_ = cmd.MarkFlagFilename("pfxfile", "p12", "pfx")
	_ = cmd.MarkFlagFilename("ca-file", "pem", "crt", "cer")
	return cmd
}

func main() {
	err := newRootCmd().ExecuteContext(context.Background())
	switch {
	case err == nil:
	case errors.Is(err, errAborted):
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, stdout io.Writer, o options) error {
	p := profile.Default
	caSource := "built-in GWDG eduroam CA"
	if o.caFile != "" {
		certs, err := cacert.Load(o.caFile)
		if err != nil {
			return fmt.Errorf("--ca-file: %w", err)
		}
		p = p.WithCA(cacert.Bundle(certs))
		caSource = o.caFile
	}
	if o.checkCA {
		return checkCA(ctx, stdout, p, caSource)
	}

	st, err := store.Default()
	if err != nil {
		return err
	}

	if o.list {
		return listBackends(ctx, p, o.lang)
	}

	var forced backend.Backend
	if o.backendID != "" {
		if forced, err = backend.Get(o.backendID); err != nil {
			return err
		}
		if err := forced.Supports(p); err != nil {
			return fmt.Errorf("%s: %w", o.backendID, err)
		}
	}

	if o.silent {
		logger := backend.DiscardLogger
		if o.debug {
			logger = log.New(os.Stderr, "DEBUG: ", 0)
		}
		logger.Printf("CA: %s", caSource)
		return runSilent(ctx, o, p, st, forced, logger)
	}

	logger := backend.DiscardLogger
	if o.debug {
		f, err := tea.LogToFile("eduroam-installer-debug.log", "DEBUG: ")
		if err != nil {
			return err
		}
		defer f.Close()
		logger = log.Default()
		logger.Printf("CA: %s", caSource)
	}
	m := tui.New(tui.Options{
		Profile:  p,
		Store:    st,
		Username: o.username,
		Password: o.password,
		PFXFile:  o.pfxFile,
		Backend:  forced,
		Log:      logger,
		Lang:     o.lang,
	})
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		return err
	}
	out := m.Outcome()
	switch {
	case out.Aborted:
		return errAborted
	case out.Err != nil:
		return out.Err
	case out.Installed:
		fmt.Println(i18n.Get(out.Lang).InstallFinished)
		if out.Result != nil {
			for _, n := range out.Result.Notes {
				fmt.Println("  " + n.In(out.Lang))
			}
		}
	}
	return nil
}

func listBackends(ctx context.Context, p *profile.Profile, lang i18n.Lang) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for _, pr := range backend.ProbeAll(ctx, p) {
		state := "usable"
		switch {
		case pr.Unsupported != nil:
			state = "unsupported: " + pr.Unsupported.Error()
		case !pr.Status.Available:
			state = "unavailable"
		}
		info := pr.Backend.Info()
		fmt.Printf("%-16s %-12s %s\n", info.ID, state, pr.Status.Detail.In(lang))
	}
	return nil
}

// runSilent performs a non-interactive installation, like the Python
// installer's --silent mode.
func runSilent(ctx context.Context, o options, p *profile.Profile, st *store.Store, b backend.Backend, logger *log.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	if b == nil {
		probes := backend.ProbeAll(ctx, p)
		for _, pr := range probes {
			logger.Printf("backend %s: available=%v %s", pr.Backend.Info().ID, pr.Status.Available, pr.Status.Detail.In(i18n.EN))
		}
		var ok bool
		if b, ok = backend.FirstUsable(probes); !ok {
			return errors.New("no usable network backend found")
		}
	}
	logger.Printf("using backend %s", b.Info().ID)

	c := creds.Credentials{Username: o.username, Password: o.password}
	switch {
	case p.UsesPassword():
		if c.Username == "" || c.Password == "" {
			return errors.New("--silent requires --username and --password")
		}
		if err := creds.ValidateUsername(p, c.Username); err != nil {
			var ve *creds.ValidationError
			if errors.As(err, &ve) {
				return errors.New(ve.Message(o.lang))
			}
			return err
		}
	case p.UsesCertificate():
		var err error
		if p.EAPInner == profile.InnerSilverBullet {
			c.P12, err = base64.StdEncoding.DecodeString(p.SBUserFile)
		} else {
			if o.pfxFile == "" {
				return errors.New("--silent requires --pfxfile for this profile")
			}
			c.P12, err = os.ReadFile(o.pfxFile)
			if err != nil {
				err = fmt.Errorf("%s: %w", i18n.Get(o.lang).UserCertMissing, err)
			}
		}
		if err != nil {
			return err
		}
		id, err := creds.P12Identity(c.P12, c.Password)
		if err != nil {
			return err
		}
		if c.Username == "" && !p.UseOtherTLSID {
			c.Username = id
		}
	}

	wired := o.wired && b.Info().SupportsWired && sysinfo.HasWiredInterface()
	if err := st.Ensure(); err != nil {
		return err
	}
	res, err := b.Install(ctx, backend.Request{
		Profile: p, Creds: c, Store: st, Wired: wired, Log: logger,
	})
	if err != nil {
		return err
	}
	fmt.Println(i18n.Get(o.lang).InstallFinished)
	for _, n := range res.Notes {
		fmt.Println("  " + n.In(o.lang))
	}
	return nil
}

// checkCA compares the CA in use with the one the institution publishes.
func checkCA(ctx context.Context, w io.Writer, p *profile.Profile, source string) error {
	if p.CAURL == "" {
		return errors.New("this profile has no published CA URL to check against")
	}
	local, err := cacert.Parse([]byte(p.CA))
	if err != nil {
		return fmt.Errorf("CA in use: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	remote, err := cacert.Fetch(ctx, nil, p.CAURL)
	if err != nil {
		return fmt.Errorf("fetching the published CA: %w", err)
	}

	fmt.Fprintf(w, "In use (%s):\n", source)
	printCerts(w, local)
	fmt.Fprintf(w, "\nPublished (%s):\n", p.CAURL)
	printCerts(w, remote)
	fmt.Fprintln(w)
	if cacert.Same(local, remote) {
		fmt.Fprintln(w, "OK: the CA in use matches the published CA.")
		return nil
	}
	fmt.Fprintf(w, "The published CA is different. Verify it with GWDG, then install with it:\n"+
		"  curl -fsSLo eduroamCA.pem %s\n"+
		"  eduroam-installer --ca-file eduroamCA.pem\n", p.CAURL)
	return errCAMismatch
}

func printCerts(w io.Writer, certs []cacert.Cert) {
	for _, c := range certs {
		fmt.Fprintf(w, "  %s\n    SHA-256  %s\n    valid    %s to %s\n",
			c.X509.Subject, c.Fingerprint(),
			c.X509.NotBefore.Format(time.DateOnly), c.X509.NotAfter.Format(time.DateOnly))
	}
}
