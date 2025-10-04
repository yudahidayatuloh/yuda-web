package models

type DataProfil struct {
	NamaK string
	Sejarah string
	Sambutan []string
	Visi string
	Misi []string
	Foto string
	Logo string
}

var IsiProfil = DataProfil {
	NamaK: "Kurniawan S.pd",
	Sejarah: "sejarahnya panjang kalo di ceritakan #priaTidakBercerita",
	Sambutan: [] string {
		"Selamat Datang Di SMKN 4 Tasikmlaya",
		"V4Tas",
		"V4Tas",
		"V4Tas",
		"V4Tas",
		"V4Tas",
	},
	Visi: "Terwujudnya lulusan yang cerdas",
	Misi: [] string {
		"Membangun Kelas yang lebih Banyak",
		"Membangun Kelas yang lebih Banyak",
		"Membangun Kelas yang lebih Banyak",
		"Membangun Kelas yang lebih Banyak",
		"Membangun Kelas yang lebih Banyak",
		"Membangun Kelas yang lebih Banyak",
	},
	Foto: "https://smkn4tsm.netlify.app/assets/kepsek.png",
	Logo: "https://smkn4-web.netlify.app/_nuxt/Logo-SMK.Ba-Cc_BE.png",
}