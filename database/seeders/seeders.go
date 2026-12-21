package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "users", Run: users, WithoutEvents: true},
	{Name: "example_game", Run: exampleGame, WithoutEvents: true},
}
