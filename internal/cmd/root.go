package cmd

import (
	"fmt"
	"log"
	"net/http"
	"time"

	gomaildir "github.com/emersion/go-maildir"
	"github.com/mhale/smtpd"
	"github.com/spf13/cobra"

	"github.com/bigkevmcd/john/pkg/handler"
	"github.com/bigkevmcd/john/pkg/httsmtp"
	"github.com/bigkevmcd/john/pkg/mailet/maildir"
)

const (
	portFlag        = "port"
	maildirFlag     = "maildir"
	initMaildirFlag = "init-maildir"

	defaultSMTPPort = 2525
	defaultHTTPPort = 8080
)

// options are the settings shared by the server commands.
type options struct {
	port        int
	maildir     string
	initMaildir bool
}

func (o *options) listenAddr() string {
	return fmt.Sprintf(":%d", o.port)
}

// serveFunc runs a server with the provided options, it only returns on
// failure.
type serveFunc func(*options) error

func makeRootCmd(serveSMTP, serveHTTP serveFunc) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "john",
		Short: "Simple Mailet processing service.",
	}
	cmd.AddCommand(makeServerCmd(
		"smtp", "Act as an SMTP server and process incoming emails",
		defaultSMTPPort, "port to receive mail on", serveSMTP))
	cmd.AddCommand(makeServerCmd(
		"http", "Accepts SMTP over HTTP - for testing purposes",
		defaultHTTPPort, "port to serve HTTP", serveHTTP))
	return cmd
}

func makeServerCmd(use, short string, defaultPort int, portUsage string, serve serveFunc) *cobra.Command {
	opts := &options{}
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return serve(opts)
		},
	}

	cmd.Flags().IntVar(&opts.port, portFlag, defaultPort, portUsage)
	cmd.Flags().BoolVar(&opts.initMaildir, initMaildirFlag, false,
		"If true, initialise the directory as a Maildir (create cur,new,tmp)")
	cmd.Flags().StringVar(&opts.maildir, maildirFlag, "./tmp", "Path to store Maildir mail")

	return cmd
}

func prepare(o *options) (*maildir.Mailet, error) {
	if o.initMaildir {
		if err := gomaildir.Dir(o.maildir).Init(); err != nil {
			return nil, fmt.Errorf("initialising Maildir %q: %w", o.maildir, err)
		}
	}
	log.Printf("listening on %s", o.listenAddr())
	return maildir.New(o.maildir), nil
}

func serveSMTP(o *options) error {
	m, err := prepare(o)
	if err != nil {
		return err
	}
	return smtpd.ListenAndServe(o.listenAddr(), handler.MakeHandler(m), "John SMTP", "")
}

func serveHTTP(o *options) error {
	m, err := prepare(o)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              o.listenAddr(),
		Handler:           httsmtp.MakeHandler(m),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
	}
	return srv.ListenAndServe()
}

// Execute is the main entry point into this component.
func Execute() {
	cobra.CheckErr(makeRootCmd(serveSMTP, serveHTTP).Execute())
}
