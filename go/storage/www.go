package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Response struct {
	Link    string `json:"link"`
	Index   uint8  `json:"index"`
	Indexes []int  `json:"indexes"`
}

func handleAnotherAddress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	i := r.URL.Query().Get("i")
	if i == "" {
		http.Error(w, "Missing query parameter 'i'", http.StatusBadRequest)
		return
	}
	value, err := strconv.Atoi(i)
	if err != nil {
		http.Error(w, "Invalid integer value", http.StatusBadRequest)
		return
	}

	if value < 0 || value > 255 {
		http.Error(w, "Value out of range for uint8", http.StatusBadRequest)
		return
	}

	uintI := uint8(value)
	w.Header().Set("Content-Type", "application/json")

	res := Response{}
	res.Index = uintI
	res.Indexes = []int{0, 1, 2}

	if uintI > 2 {
		json.NewEncoder(w).Encode(res)
		return
	} else if storage == nil {
		http.Error(w, "Server not ready", http.StatusInternalServerError)
		return
	}

	if res_, err := storage.GetDataById(uintI); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else {

		if j := findFirstNull(res_); j == -1 {
			res.Link = string(res_)
		} else {
			res.Link = string(res_[:j])
		}

		json.NewEncoder(w).Encode(res)
		return
	}

}
