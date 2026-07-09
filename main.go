// Command gotify-fixture boots the real gotify router (verbatim, minus OIDC)
// against the trivial in-memory database fake, proving the whole module
// compiles, links, and can serve real HTTP requests.
package main

import (
	"fmt"

	"github.com/gotify/server/v2/config"
	"github.com/gotify/server/v2/database"
	"github.com/gotify/server/v2/model"
	"github.com/gotify/server/v2/router"
)

func main() {
	db := database.New()

	conf := &config.Configuration{
		Server: config.Server{
			ListenAddr: "",
			Port:       8080,
			SSL: config.SSL{
				Enabled: false,
			},
			Stream: config.Stream{
				PingPeriodSeconds: 45,
			},
			TrustedProxies: []string{},
		},
		UploadedImagesDir: "data/images/",
		PluginsDir:        "",
		PassStrength:      10,
		Registration:      true,
		OIDC: config.OIDC{
			Enabled: false,
		},
	}

	vInfo := &model.VersionInfo{
		Version:   "fixture",
		Commit:    "none",
		BuildDate: "unknown",
	}

	g, closeStream := router.Create(db, vInfo, conf)
	defer closeStream()

	fmt.Println("gotify-fixture listening on :8080")
	if err := g.Run(":8080"); err != nil {
		panic(err)
	}
}
