package models

type DataGaleri struct {
	Judul string
	Foto string
	Tahun int
}

var IsiGaleri = []DataGaleri {
	{
		Judul: "Ekologi",
		Foto:  "https://aqinbfwyqxlynlxybhod.supabase.co/storage/v1/object/public/img_galeri/ekologi.jpg",
		Tahun: 2025,
	},
	{
		Judul: "Hari Guru",
		Foto:  "https://aqinbfwyqxlynlxybhod.supabase.co/storage/v1/object/public/img_galeri/hari_guru.JPG",
		Tahun: 2025,
	},
	{
		Judul: "Jalan Sehat HUT RI 80",
		Foto:  "https://aqinbfwyqxlynlxybhod.supabase.co/storage/v1/object/public/img_galeri/jalan_sehat.JPG",
		Tahun: 2025,
	},
	{
		Judul: "Job Fair",
		Foto:  "https://aqinbfwyqxlynlxybhod.supabase.co/storage/v1/object/public/img_galeri/job_fair.jpg",
		Tahun: 2025,
	},
}