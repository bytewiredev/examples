// Todo example — demonstrates If, For, ListSignal, and reactive attributes.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"

	"github.com/bytewiredev/bytewire/pkg/dom"
	"github.com/bytewiredev/bytewire/pkg/engine"
	"github.com/bytewiredev/bytewire/pkg/style"
)

type Todo struct {
	ID        string
	Text      string
	Completed bool
}

var todoCounter int

func nextTodoID() string {
	todoCounter++
	return fmt.Sprintf("todo-%d", todoCounter)
}

func todoApp(s *engine.Session) *dom.Node {
	todos := dom.NewListSignal([]Todo{})
	inputVal := dom.NewSignal("")
	todoCounter = 0

	// Derived signal: number of items
	itemCount := dom.NewSignal(0)
	todos.Observe(func(items []Todo) {
		itemCount.Set(len(items))
	})

	return dom.Div(
		dom.Class(style.Classes(style.Flex, style.FlexCol, style.ItemsCenter, style.Gap4, style.P8, style.MaxWLg)),
		dom.Children(
			dom.H1(
				dom.Class(style.Classes(style.Text3Xl, style.FontBold, style.TextGray900)),
				dom.Children(dom.Text("Bytewire Todo")),
			),

			// Add form
			dom.Form(
				dom.Class(style.Classes(style.Flex, style.Gap4, style.WFull)),
				dom.OnSubmit(func(_ []byte) {
					text := inputVal.Get()
					if strings.TrimSpace(text) == "" {
						return
					}
					todos.Append(Todo{
						ID:   nextTodoID(),
						Text: text,
					})
					inputVal.Set("")
				}),
				dom.Children(
					dom.Input(
						dom.Attr("type", "text"),
						dom.Attr("placeholder", "What needs to be done?"),
						dom.Class(style.Classes(style.Border, style.BorderGray300, style.RoundedMd, style.Px4, style.Py2)),
						dom.AttrF(inputVal, "value", func(v string) string { return v }),
						dom.OnInput(func(payload []byte) {
							inputVal.Set(string(payload))
						}),
					),
					dom.Button(
						dom.Attr("type", "submit"),
						dom.Class(style.Classes(
							style.BgBlue500, style.TextWhite, style.Px4, style.Py2,
							style.RoundedMd, style.FontMedium,
						)),
						dom.Children(dom.Text("Add")),
					),
				),
			),

			// Empty state
			dom.If(itemCount, func(v int) bool { return v == 0 },
				func() *dom.Node {
					return dom.P(
						dom.Class(style.Classes(style.TextGray700)),
						dom.Children(dom.Text("No todos yet. Add one above!")),
					)
				},
				nil,
			),

			// Todo list
			dom.If(itemCount, func(v int) bool { return v > 0 },
				func() *dom.Node {
					return dom.Ul(
						dom.Class(style.Classes(style.WFull, style.Flex, style.FlexCol, style.Gap2)),
						dom.Children(
							dom.For(todos, func(t Todo) string { return t.ID },
								func(t Todo) *dom.Node {
									completed := dom.NewSignal(t.Completed)
									return dom.Li(
										dom.Class(style.Classes(style.Flex, style.ItemsCenter, style.JustifyBetween, style.P4, style.Border, style.BorderGray300, style.RoundedMd)),
										dom.Children(
											dom.Span(
												dom.ClassF(completed, func(v bool) string {
													if v {
														return style.Classes(style.TextGray700)
													}
													return style.Classes(style.TextGray900, style.FontMedium)
												}),
												dom.StyleF(completed, "text-decoration", func(v bool) string {
													if v {
														return "line-through"
													}
													return "none"
												}),
												dom.Children(dom.Text(t.Text)),
											),
											dom.Div(
												dom.Class(style.Classes(style.Flex, style.Gap2)),
												dom.Children(
													dom.Button(
														dom.Class(style.Classes(style.BgGreen500, style.TextWhite, style.Px4, style.Py2, style.RoundedMd)),
														dom.Children(dom.Text("Toggle")),
														dom.OnClick(func(_ []byte) {
															completed.Update(func(v bool) bool { return !v })
															todoID := t.ID
															todos.Update(func(items []Todo) []Todo {
																for i := range items {
																	if items[i].ID == todoID {
																		items[i].Completed = !items[i].Completed
																		break
																	}
																}
																return items
															})
														}),
													),
													dom.Button(
														dom.Class(style.Classes(style.BgRed500, style.TextWhite, style.Px4, style.Py2, style.RoundedMd)),
														dom.Children(dom.Text("Delete")),
														dom.OnClick(func(_ []byte) {
															todoID := t.ID
															todos.Update(func(items []Todo) []Todo {
																result := make([]Todo, 0, len(items))
																for _, item := range items {
																	if item.ID != todoID {
																		result = append(result, item)
																	}
																}
																return result
															})
														}),
													),
												),
											),
										),
									)
								},
							),
						),
					)
				},
				nil,
			),
		),
	)
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := engine.NewServer(":4434", nil, todoApp,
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
