package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func reportJSON(r Report) map[string]any {
	values := []int{}
	labels := []string{}
	rows := []map[string]string{}
	for i, p := range r.Poses {
		values = append(values, p.HoldSec)
		labels = append(labels, fmt.Sprintf("%d", i+1))
		rows = append(rows, map[string]string{"k": "pose_" + p.Key, "v": FormatClock(p.HoldSec)})
	}
	return map[string]any{
		"metrics": []map[string]string{
			{"k": "total", "v": FormatClock(r.TotalSec)},
			{"k": "poses", "v": fmt.Sprintf("%d", len(r.Poses))},
			{"k": "breaths", "v": fmt.Sprintf("%d", r.Breaths)},
			{"k": "intensity", "v": fmt.Sprintf("%.1f", r.Intensity)},
		},
		"rows": rows,
		"hero": map[string]any{"values": values, "labels": labels},
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1716","porta":17160}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, reportJSON(Analyze(DemoInput())))
	})
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		writeJSON(w, reportJSON(Analyze(in)))
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1716 Yoga Flow Planner at http://127.0.0.1:17160")
	return http.ListenAndServe("127.0.0.1:17160", handler())
}
