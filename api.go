package main

import (
	"encoding/json"
	"html/template"
	"net/http"
)

type Coin struct {
	Price float64
}

func NewCoin(price float64) *Coin {
	return &Coin{
		Price: price,
	}
}

type Template struct {
	templates *template.Template
}

type Context struct {
	w   http.ResponseWriter
	req *http.Request
	t   *Template
}

func (c *Context) render(name string, data any) error {
	return c.t.templates.ExecuteTemplate(c.w, name, data)
}

func (c *Context) writeJSON(s int, v any) error {
	c.w.Header().Set("Content-type", "application/json")
	c.w.WriteHeader(s)
	return json.NewEncoder(c.w).Encode(&v)
}

type APIServer struct {
	ListenAddr string
	price      PriceFetcher
}

func NewAPIServer(listenAddr string, price PriceFetcher) *APIServer {
	return &APIServer{
		ListenAddr: listenAddr,
		price:      price,
	}
}

func (s *APIServer) Run() {
	t := &Template{
		templates: template.Must(template.ParseGlob("public/*.html")),
	}

	http.HandleFunc("/price", makeHTTPhandler(s.handleFetchBTC, t))

	http.ListenAndServe(s.ListenAddr, nil)
}

func (s *APIServer) handleFetchBTC(c *Context) error {
	price, err := s.price.FetchBTC(c)
	if err != nil {
		return err
	}
	btc := NewCoin(price)

	return c.render("fetcher.html", btc)
}

type APIFunc func(c *Context) error

func makeHTTPhandler(fn APIFunc, t *Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := &Context{
			w:   w,
			req: r,
			t:   t,
		}
		if err := fn(ctx); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			ctx.writeJSON(http.StatusBadRequest, map[string]any{"error": err.Error()})
		}
	}
}
