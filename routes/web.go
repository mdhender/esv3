package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admingamegamemasters"
	"app/handlers/admingames"
	"app/handlers/dashboard"
	"app/handlers/gameassets"
	"app/handlers/gameclusterplanets"
	"app/handlers/gameclusters"
	"app/handlers/gameclusterstellia"
	"app/handlers/gamedefaulttemplates"
	"app/handlers/gamegamemasters"
	"app/handlers/gameimports"
	"app/handlers/gameinvitations"
	"app/handlers/gamenations"
	"app/handlers/gamependinginvitations"
	"app/handlers/gameplayers"
	"app/handlers/games"
	"app/handlers/gamespecies"
	"app/handlers/gamestages"
	"app/handlers/gameturnexecutions"
	"app/handlers/gameturnlocks"
	"app/handlers/gameturnphases"
	"app/handlers/gameturnreleases"
	"app/handlers/gameturns"
	"app/handlers/impersonations"
	"app/handlers/nationassignments"
	"app/handlers/playergamepreferences"
	"app/handlers/playergames"
	"app/handlers/playerinvitations"
	"app/handlers/playerturns"
	"app/handlers/sessions"
	"app/handlers/templates"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Inertia("/landing-variant-1", "LandingVariants/Variant1").Name("landing-variants.1")
	route.Inertia("/landing-variant-1a", "LandingVariants/Variant1a").Name("landing-variants.1a")
	route.Inertia("/landing-variant-1b", "LandingVariants/Variant1b").Name("landing-variants.1b")
	route.Inertia("/landing-variant-2", "LandingVariants/Variant2").Name("landing-variants.2")
	route.Inertia("/landing-variant-2a", "LandingVariants/Variant2a").Name("landing-variants.2a")
	route.Inertia("/landing-variant-2b", "LandingVariants/Variant2b").Name("landing-variants.2b")
	route.Inertia("/landing-variant-3", "LandingVariants/Variant3").Name("landing-variants.3")
	route.Inertia("/landing-variant-3a", "LandingVariants/Variant3a").Name("landing-variants.3a")
	route.Inertia("/landing-variant-3b", "LandingVariants/Variant3b").Name("landing-variants.3b")
	route.Inertia("/landing-variant-4", "LandingVariants/Variant4").Name("landing-variants.4")
	route.Inertia("/landing-variant-4a", "LandingVariants/Variant4a").Name("landing-variants.4a")
	route.Inertia("/landing-variant-4b", "LandingVariants/Variant4b").Name("landing-variants.4b")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/impersonations/{user}", impersonations.Store).Name("impersonations.store")
		route.Delete("/impersonations", impersonations.Destroy).Name("impersonations.destroy")

		route.Get("/games", playergames.Index).Name("games.index")
		route.Get("/games/{game}", playergames.Show).Name("games.show")
		route.Get("/games/{game}/turns/{turn}", playerturns.Show).Name("games.turns.show")
		route.Patch("/games/{game}/preferences", playergamepreferences.Update).Name("games.preferences.update")
		route.Patch("/game-invitations/{invitation}", playerinvitations.Update).Name("game-invitations.update")

		route.Prefix("/admin").Name("admin.").Group(func(route *routing.Router) {
			route.Get("/games", admingames.Index).Name("games.index")
			route.Get("/games/{game}", admingames.Show).Name("games.show")

			route.Post("/games/{game}/gamemasters", admingamegamemasters.Store).Name("games.gamemasters.store")
			route.Patch("/games/{game}/gamemasters/{gamemaster}", admingamegamemasters.Update).Name("games.gamemasters.update")
		})

		route.Prefix("/gamemaster").Name("gamemaster.").Group(func(route *routing.Router) {
			route.Get("/templates", templates.Index).Name("templates.index")
			route.Post("/templates", templates.Store).Name("templates.store")
			route.Delete("/templates/{template}", templates.Destroy).Name("templates.destroy")

			route.Get("/games", games.Index).Name("games.index")
			route.Get("/games/create", games.Create).Name("games.create")
			route.Post("/games", games.Store).Name("games.store")
			route.Get("/games/{game}", games.Show).Name("games.show")
			route.Get("/games/{game}/edit", games.Edit).Name("games.edit")
			route.Patch("/games/{game}", games.Update).Name("games.update")
			route.Patch("/games/{game}/default-template", gamedefaulttemplates.Update).Name("games.default-template.update")

			route.Get("/games/{game}/import", gameimports.Create).Name("games.import.create")
			route.Post("/games/{game}/import", gameimports.Store).Name("games.import.store")

			route.Get("/games/{game}/cluster", gameclusters.Show).Name("games.cluster.show")
			route.Get("/games/{game}/cluster/planets", gameclusterplanets.Index).Name("games.cluster.planets.index")
			route.Get("/games/{game}/cluster/stellia/{stellium}", gameclusterstellia.Show).Name("games.cluster.stellia.show")

			route.Post("/games/{game}/stage", gamestages.Store).Name("games.stages.store")
			route.Get("/games/{game}/assets", gameassets.Index).Name("games.assets.index")
			route.Post("/games/{game}/assets", gameassets.Store).Name("games.assets.store")
			route.Post("/games/{game}/turns", gameturns.Store).Name("games.turns.store")
			route.Get("/games/{game}/turns/{turn}", gameturns.Show).Name("games.turns.show")
			route.Post("/games/{game}/turns/{turn}/lock", gameturnlocks.Store).Name("games.turns.lock.store")
			route.Delete("/games/{game}/turns/{turn}/lock", gameturnlocks.Destroy).Name("games.turns.lock.destroy")
			route.Get("/games/{game}/turns/{turn}/execution", gameturnexecutions.Show).Name("games.turns.execution.show")
			route.Post("/games/{game}/turns/{turn}/execution", gameturnexecutions.Store).Name("games.turns.execution.store")
			route.Delete("/games/{game}/turns/{turn}/execution", gameturnexecutions.Destroy).Name("games.turns.execution.destroy")
			route.Get("/games/{game}/turns/{turn}/execution/phases/{phase}", gameturnphases.Show).Name("games.turns.execution.phases.show")
			route.Patch("/games/{game}/turns/{turn}/execution/phases/{phase}", gameturnphases.Update).Name("games.turns.execution.phases.update")
			route.Post("/games/{game}/turns/{turn}/release", gameturnreleases.Store).Name("games.turns.release.store")

			route.Post("/games/{game}/gamemasters", gamegamemasters.Store).Name("games.gamemasters.store")
			route.Patch("/games/{game}/gamemasters/{gamemaster}", gamegamemasters.Update).Name("games.gamemasters.update")

			route.Patch("/games/{game}/players/{player}", gameplayers.Update).Name("games.players.update")

			route.Post("/games/{game}/invitations", gameinvitations.Store).Name("games.invitations.store")
			route.Delete("/games/{game}/invitations/pending", gamependinginvitations.Destroy).Name("games.invitations.pending.destroy")
			route.Delete("/games/{game}/invitations/{invitation}", gameinvitations.Destroy).Name("games.invitations.destroy")

			route.Post("/games/{game}/species", gamespecies.Store).Name("games.species.store")
			route.Get("/games/{game}/species/{species}", gamespecies.Show).Name("games.species.show")
			route.Patch("/games/{game}/species/{species}", gamespecies.Update).Name("games.species.update")
			route.Delete("/games/{game}/species/{species}", gamespecies.Destroy).Name("games.species.destroy")

			route.Get("/games/{game}/nations", gamenations.Index).Name("games.nations.index")
			route.Post("/games/{game}/nations", gamenations.Store).Name("games.nations.store")
			route.Get("/games/{game}/nations/{nation}/edit", gamenations.Edit).Name("games.nations.edit")
			route.Patch("/games/{game}/nations/{nation}", gamenations.Update).Name("games.nations.update")
			route.Delete("/games/{game}/nations/{nation}", gamenations.Destroy).Name("games.nations.destroy")

			route.Post("/games/{game}/nations/{nation}/assignments", nationassignments.Store).Name("games.nations.assignments.store")
			route.Patch("/games/{game}/nations/{nation}/assignments/{assignment}", nationassignments.Update).Name("games.nations.assignments.update")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
