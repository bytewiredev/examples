// Pages example — multi-page Bytewire app with router.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/bytewiredev/bytewire/pkg/dom"
	"github.com/bytewiredev/bytewire/pkg/engine"
	"github.com/bytewiredev/bytewire/pkg/router"
	"github.com/bytewiredev/bytewire/pkg/style"
)

func pagesApp(s *engine.Session) *dom.Node {
	r := router.New()
	r.Handle("/", homePage)
	r.Handle("/about", aboutPage)
	r.Handle("/users/:id", userPage)
	r.NotFound(notFoundPage)

	return dom.Div(
		dom.Children(
			navBar(s),
			r.Mount(s),
		),
	)
}

func navBar(s *engine.Session) *dom.Node {
	return dom.Nav(
		dom.Class(style.Classes(style.Flex, style.Gap4, style.P4, style.BgGray100)),
		dom.Children(
			dom.A(dom.Link("/"), dom.Children(dom.Text("Home"))),
			dom.A(dom.Link("/about"), dom.Children(dom.Text("About"))),
			dom.A(dom.Link("/users/1"), dom.Children(dom.Text("User 1"))),
			dom.A(dom.Link("/users/42"), dom.Children(dom.Text("User 42"))),
		),
	)
}

func homePage(s *engine.Session) *dom.Node {
	return dom.Main(
		dom.Class(string(style.P8)),
		dom.Children(
			dom.H1(
				dom.Class(style.Classes(style.Text3Xl, style.FontBold)),
				dom.Children(dom.Text("Home")),
			),
			dom.P(dom.Children(dom.Text("Welcome to the Bytewire pages example."))),
		),
	)
}

func aboutPage(s *engine.Session) *dom.Node {
	return dom.Main(
		dom.Class(string(style.P8)),
		dom.Children(
			dom.H1(
				dom.Class(style.Classes(style.Text3Xl, style.FontBold)),
				dom.Children(dom.Text("About")),
			),
			dom.P(dom.Children(dom.Text("Bytewire is a server-driven UI framework using binary protocol over WebTransport."))),
		),
	)
}

func userPage(s *engine.Session) *dom.Node {
	userID := s.RouteParam("id")
	return dom.Main(
		dom.Class(string(style.P8)),
		dom.Children(
			dom.H1(
				dom.Class(style.Classes(style.Text3Xl, style.FontBold)),
				dom.Children(dom.Text(fmt.Sprintf("User %s", userID))),
			),
			dom.P(dom.Children(dom.Text(fmt.Sprintf("Viewing profile for user %s.", userID)))),
		),
	)
}

func notFoundPage(s *engine.Session) *dom.Node {
	return dom.Main(
		dom.Class(string(style.P8)),
		dom.Children(
			dom.H1(
				dom.Class(style.Classes(style.Text3Xl, style.FontBold)),
				dom.Children(dom.Text("404 — Not Found")),
			),
			dom.P(dom.Children(dom.Text("The page you requested does not exist."))),
			dom.A(dom.Link("/"), dom.Children(dom.Text("Go home"))),
		),
	)
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := engine.NewServer(":4433", nil, pagesApp,
		engine.WithLogger(logger),
		engine.WithStaticDir("static"),
		engine.WithCSS(style.GenerateAll()),
	)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := srv.ListenAndServe(ctx); err != nil {
		logger.Error("server error", "error", err)
	}
}
