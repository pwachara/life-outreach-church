
package main

import (
	"fmt"
	"net/http"
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/jsvm"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "startup error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir: "./pb_data",
	})

	// Register JavaScript hooks and migrations.
	jsvm.MustRegister(app, jsvm.Config{
		MigrationsDir: "./pb_migrations",
		HooksDir:      "./pb_hooks",
	})

	// Register migration commands.
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Dir:          "./pb_migrations",
		Automigrate:  true,
		TemplateLang: migratecmd.TemplateLangJS,
	})

	// Register Go image processing hooks.
	if err := RegisterImageHooks(app, DefaultImageProcessor); err != nil {
		return fmt.Errorf("register image processing hooks: %w", err)
	}

	// Serve frontend static files.
	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(e *core.ServeEvent) error {
			if !e.Router.HasRoute(http.MethodGet, "/{path...}") {
				e.Router.GET(
					"/{path...}",
					apis.Static(os.DirFS("./pb_public"), true),
				)
			}

			return e.Next()
		},
		Priority: 999,
	})

	// Start PocketBase.
	return app.Start()
}
