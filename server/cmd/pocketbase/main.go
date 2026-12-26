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
	"life-outreach-church/server"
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

	jsvm.MustRegister(app, jsvm.Config{
		MigrationsDir: "./pb_migrations",
		HooksDir:      "./pb_hooks",
	})

	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Dir:          "./pb_migrations",
		Automigrate:  true,
		TemplateLang: migratecmd.TemplateLangJS,
	})

	if err := installImageHooks(app); err != nil {
		return fmt.Errorf("install image hooks: %w", err)
	}

	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(e *core.ServeEvent) error {
			if !e.Router.HasRoute(http.MethodGet, "/{path...}") {
				e.Router.GET("/{path...}", apis.Static(os.DirFS("./pb_public"), true))
			}
			return e.Next()
		},
		Priority: 999,
	})

	return app.Start()
}

func installImageHooks(app core.App) error {
	imageHook := server.NewImageRecordHook(server.DefaultImageProcessor)

	processBanner := func(e *core.RecordRequestEvent) error {
		if err := imageHook.ProcessImageUpload(e.Record, "image", e.Request); err != nil {
			return err
		}
		if err := imageHook.ProcessImageUpload(e.Record, "imagePortrait", e.Request); err != nil {
			return err
		}
		return e.Next()
	}

	processEvent := func(e *core.RecordRequestEvent) error {
		if err := imageHook.ProcessImageUpload(e.Record, "image", e.Request); err != nil {
			return err
		}
		return e.Next()
	}

	app.OnRecordCreateRequest("banners").BindFunc(processBanner)
	app.OnRecordUpdateRequest("banners").BindFunc(processBanner)
	app.OnRecordCreateRequest("events").BindFunc(processEvent)
	app.OnRecordUpdateRequest("events").BindFunc(processEvent)

	return nil
}
