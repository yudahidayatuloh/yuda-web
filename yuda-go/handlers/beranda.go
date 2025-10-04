package handlers

import (
	"html/template"
	"net/http"
	"yuda-go/models"
	"yuda-go/utils"
)



func BerandaHandler(w http.ResponseWriter, r *http.Request) {
	var jurusanWithColors []models.DataJurusan
	for _, j := range models.IsiJurusan {
		j.Warna = utils.AmbilWarna(j.NamaJ)
		jurusanWithColors = append(jurusanWithColors, j)
	}

	
	page := struct {
		Title string
		Jurusan []models.DataJurusan
		JumlahJ int
		JumlahE int
		JumlahS int
	}{
		Title: "Beranda",
		Jurusan: jurusanWithColors,
		JumlahJ: len(jurusanWithColors),
		JumlahE: len(models.IsiEskul),
		JumlahS: len(models.IsiSiswa),
	}

	renderTemplate(w, "beranda.html", page)
}

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t, err := template.ParseFiles("templates/" + tmpl,"templates/layout.html")
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := t.Execute(w, data); err != nil {
		http.Error(w, "Render error: "+err.Error(), http.StatusInternalServerError)
	}
}