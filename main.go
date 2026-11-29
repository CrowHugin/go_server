package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"log"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) handlerHealth(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	bloc := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileserverHits.Load())
	w.Write([]byte(bloc))
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		cfg.fileserverHits.Store(0)
}

func ( cfg *apiConfig) handlerChrip (w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Content string `json:"body"`
	}

	type returnValsErr struct {
		Error string `json:"error"`
	}

	type returnValsValid struct {
		Valid bool `json:"valid"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Something went wrong")
		w.WriteHeader(400)
	}
	length := len(params.Content)
	if length >= 140 {
		errorMess := fmt.Sprint("ERROR: body has more than 140 charateres")
		respBodyError := returnValsErr{
				Error: errorMess,
			}
		dataErr, err := json.Marshal(respBodyError)
		if err != nil {
			log.Printf("Error while marshalling JSON: %s", err)
			w.WriteHeader(400)
			return 
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		w.Write(dataErr)
		return
	}
	respBody := returnValsValid {
		Valid: true,
	}
	data, err := json.Marshal(respBody)
	if err != nil {
		log.Printf("Error while marshalling JSON: %s", err)
		w.WriteHeader(400)
		return 
	}
	w.Header().Set("Content-Type", "application/json")
  w.WriteHeader(200)
	w.Write(data)
}

func main() {
	apiCfg := &apiConfig{}
	mux := http.NewServeMux()
	fileServer := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileServer))
	mux.HandleFunc("GET /api/healthz", apiCfg.handlerHealth)
	mux.HandleFunc("POST /api/validate_chirp", apiCfg.handlerChrip)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)

	server := &http.Server{Handler: mux, Addr: ":8081"}
	err := server.ListenAndServe()
	if err != nil {
		fmt.Print("Error: ", err)
	}
}
