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
	"app/handlers/gamegamemasters"
	"app/handlers/gameinvitations"
	"app/handlers/gameplayers"
	"app/handlers/games"
	"app/handlers/gamestages"
	"app/handlers/impersonations"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/impersonations/{user}", impersonations.Store).Name("impersonations.store")
		route.Delete("/impersonations", impersonations.Destroy).Name("impersonations.destroy")

		route.Prefix("/admin").Name("admin.").Group(func(route *routing.Router) {
			route.Get("/games", admingames.Index).Name("games.index")
			route.Get("/games/{game}", admingames.Show).Name("games.show")

			route.Post("/games/{game}/gamemasters", admingamegamemasters.Store).Name("games.gamemasters.store")
			route.Patch("/games/{game}/gamemasters/{gamemaster}", admingamegamemasters.Update).Name("games.gamemasters.update")
		})

		route.Prefix("/gamemaster").Name("gamemaster.").Group(func(route *routing.Router) {
			route.Get("/games", games.Index).Name("games.index")
			route.Get("/games/create", games.Create).Name("games.create")
			route.Post("/games", games.Store).Name("games.store")
			route.Get("/games/{game}", games.Show).Name("games.show")
			route.Get("/games/{game}/edit", games.Edit).Name("games.edit")
			route.Patch("/games/{game}", games.Update).Name("games.update")

			route.Post("/games/{game}/stage", gamestages.Store).Name("games.stages.store")

			route.Post("/games/{game}/gamemasters", gamegamemasters.Store).Name("games.gamemasters.store")
			route.Patch("/games/{game}/gamemasters/{gamemaster}", gamegamemasters.Update).Name("games.gamemasters.update")

			route.Patch("/games/{game}/players/{player}", gameplayers.Update).Name("games.players.update")

			route.Post("/games/{game}/invitations", gameinvitations.Store).Name("games.invitations.store")
			route.Delete("/games/{game}/invitations/{invitation}", gameinvitations.Destroy).Name("games.invitations.destroy")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
