package cli

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ghast/template/internal/server"
	"github.com/spf13/cobra"
)

var (
	port         string
	databasePath string
	staticPath   string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "ghast-app",
	Short: "A Go web application template",
	Long: `Ghast Template is a production-ready Go web application template
featuring Chi router, Templ templates, Tailwind CSS, HTMX, and SQLite.`,
}

// serverCmd starts the HTTP server
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the HTTP server",
	Long:  `Start the HTTP server and serve the web application`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := server.Config{
			Port:            port,
			DatabasePath:    databasePath,
			StaticFilesPath: staticPath,
		}

		srv, err := server.New(cfg)
		if err != nil {
			return fmt.Errorf("failed to create server: %w", err)
		}

		// Handle graceful shutdown
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		go func() {
			<-sigChan
			log.Println("Received shutdown signal...")
			if err := srv.Shutdown(nil); err != nil {
				log.Printf("Shutdown error: %v", err)
			}
		}()

		return srv.Start()
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)

	serverCmd.Flags().StringVar(&port, "port", "8080", "Port to run the server on")
	serverCmd.Flags().StringVar(&databasePath, "db", "data/app.db", "Path to SQLite database")
	serverCmd.Flags().StringVar(&staticPath, "static", "web/static", "Path to static files")
}

// Execute adds all child commands to the root command and sets flags appropriately
func Execute() error {
	return rootCmd.Execute()
}
