package main

import (
	"log"
	"os"
	"strings"

	"familytree/backend/internal/hooks"
	"familytree/backend/internal/routes"
	_ "familytree/backend/migrations"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
)

func main() {
	app := pocketbase.New()

	goRun := strings.HasPrefix(os.Args[0], os.TempDir())
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Automigrate: goRun,
	})

	app.OnBootstrap().BindFunc(func(e *core.BootstrapEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		return applyS3ConfigFromEnv(e.App)
	})

	hooks.Register(app)
	routes.Register(app)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		if _, err := os.Stat("./pb_public"); err == nil {
			se.Router.GET("/{path...}", apis.Static(os.DirFS("./pb_public"), true))
		}
		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func applyS3ConfigFromEnv(app core.App) error {
	settings := app.Settings()
	endpoint := strings.TrimSpace(os.Getenv("S3_ENDPOINT"))

	if endpoint == "" {
		if settings.S3.Enabled {
			settings.S3.Enabled = false
			return app.Save(settings)
		}
		return nil
	}

	forcePathStyle := strings.ToLower(strings.TrimSpace(os.Getenv("S3_FORCE_PATH_STYLE"))) != "false"
	desired := core.S3Config{
		Enabled:        true,
		Endpoint:       endpoint,
		Bucket:         strings.TrimSpace(os.Getenv("S3_BUCKET")),
		Region:         strings.TrimSpace(os.Getenv("S3_REGION")),
		AccessKey:      strings.TrimSpace(os.Getenv("S3_ACCESS_KEY")),
		Secret:         strings.TrimSpace(os.Getenv("S3_SECRET_KEY")),
		ForcePathStyle: forcePathStyle,
	}

	if settings.S3 == desired {
		return nil
	}

	settings.S3 = desired
	return app.Save(settings)
}
