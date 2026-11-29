package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"os"

	"github.com/HarshDeshmukh26/Providers/third_party/go/openai-model-provider/openaiproxy"
	"github.com/HarshDeshmukh26/Providers/third_party/go/openai-model-provider/proxy"
)

func main() {
	apiKey := os.Getenv("FRAGAI_OPENAI_MODEL_PROVIDER_API_KEY")
	if apiKey == "" {
		fmt.Println("FRAGAI_OPENAI_MODEL_PROVIDER_API_KEY environment variable not set, credential must be provided on a per-request basis")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	cfg := &proxy.Config{
		APIKey:                apiKey,
		PersonalAPIKeyHeader:  "X-FragAI-FRAGAI_OPENAI_MODEL_PROVIDER_API_KEY",
		ListenPort:            port,
		BaseURL:               "https://api.openai.com/v1",
		RewriteModelsFn:       proxy.DefaultRewriteModelsResponse,
		Name:                  "OpenAI",
		CustomPathHandleFuncs: map[string]http.HandlerFunc{},
	}

	if err := cfg.Validate(); err != nil {
		os.Exit(1)
	}

	if len(os.Args) > 1 && os.Args[1] == "validate" {
		return
	}

	openaiProxy := openaiproxy.NewServer(cfg)
	cfg.CustomPathHandleFuncs["/v1/"] = (&httputil.ReverseProxy{
		Director: openaiProxy.Openaiv1ProxyRedirect,
	}).ServeHTTP

	if err := proxy.Run(cfg); err != nil {
		panic(err)
	}
}
