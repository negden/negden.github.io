package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"net/http"
)

type Page struct{ Path, Filename, View, Title, Description string }

func Pages() []Page {
	return []Page{
		{"/", "index.html", "home", "Negden — A home for your film stories", "Negden: lưu trữ ảnh film theo cuộn, Polaroid và widget cho iPhone, iPad. Hỗ trợ và chính sách quyền riêng tư."},
		{"/support.html", "support.html", "support", "Negden — Support / Hỗ trợ", "Hướng dẫn và liên hệ hỗ trợ Negden: Negden.contact@gmail.com."},
		{"/privacy.html", "privacy.html", "privacy", "Negden — Privacy Policy / Quyền riêng tư", "Chính sách quyền riêng tư Negden: dữ liệu trên thiết bị, Photos, Camera, StoreKit, tỷ giá, widget và hỗ trợ."},
	}
}
func Web(route *routing.Router, cfg *config.Config) {
	for _, page := range Pages() {
		route.View(page.Path, page.View, page)
		if page.Path == "/" {
			route.View("/index.html", page.View, page)
		}
	}
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
