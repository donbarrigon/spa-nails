package seeders

import laravel "go.laravel.com"

// All corre en orden: los roles usan los permisos, y los usuarios necesitan el
// rol customer.
var All = []laravel.Seeder{
	{Name: "permissions", Run: permissions},
	{Name: "roles", Run: roles},
	{Name: "users", Run: users},
	{Name: "owner", Run: owner},
	{Name: "catalog", Run: catalog},
}
