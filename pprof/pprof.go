package pprof

import (
	"log"
	"net/http"
	"net/http/pprof"
)

func Pprof(addr string) {
	addrTmp := addr
	if addrTmp == "" {
		addrTmp = ":6060"
	}
	//nolint:gosec // pprof 诊断端口仅用于内部排障, 不对外暴露, 无需读写超时
	err := http.ListenAndServe(addrTmp, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func RegisterHandlers(h func(pattern string, handler func(http.ResponseWriter, *http.Request))) {
	h("/debug/pprof/", pprof.Index)
	h("/debug/pprof/cmdline", pprof.Cmdline)
	h("/debug/pprof/profile", pprof.Profile)
	h("/debug/pprof/symbol", pprof.Symbol)
	h("/debug/pprof/trace", pprof.Trace)
	h("/debug/pprof/allocs", pprof.Handler("allocs").ServeHTTP)
	h("/debug/pprof/heap", pprof.Handler("heap").ServeHTTP)
	h("/debug/pprof/goroutine", pprof.Handler("goroutine").ServeHTTP)
	h("/debug/pprof/block", pprof.Handler("block").ServeHTTP)
	h("/debug/pprof/threadcreate", pprof.Handler("threadcreate").ServeHTTP)
}
