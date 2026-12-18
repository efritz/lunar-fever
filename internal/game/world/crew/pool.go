package crew

// FirstNames are the first names of the pool: an international crew of 2155, of a lunar city
// and the rail-and-freight company that runs it. None is the first name of a person of the crew
// of the 1982 film that the game takes its dread from.
var FirstNames = [48]string{
	"Ines", "Mateo", "Amara", "Kenji", "Lena", "Tomasz", "Priya", "Oluwaseun",
	"Sofia", "Dmitri", "Mei", "Rashid", "Greta", "Joaquin", "Noor", "Henrik",
	"Yuki", "Camila", "Anselm", "Thandiwe", "Ravi", "Elif", "Bastian", "Marisol",
	"Takeshi", "Ingrid", "Emeka", "Livia", "Soren", "Zainab", "Pavel", "Imani",
	"Rosalind", "Haruto", "Delphine", "Kwame", "Alma", "Nikolai", "Farah", "Teodor",
	"Mirela", "Jun", "Odalys", "Casimir", "Leila", "Anders", "Xiomara", "Idris",
}

// Surnames are the surnames of the pool, as international as the first names, and as free of the
// surnames of the crew of the film.
var Surnames = [48]string{
	"Varga", "Okafor", "Lindqvist", "Tanaka", "Moreau", "Castellano", "Nowak", "Haddad",
	"Petrov", "Adeyemi", "Johansson", "Reyes", "Kowalczyk", "Bianchi", "Mensah", "Sato",
	"Duarte", "Novak", "Farouk", "Hollis", "Ivanova", "Takahashi", "Brandt", "Osei",
	"Marchetti", "Kovac", "Nakamura", "Ferreira", "Aalto", "Rahman", "Vogel", "Silva",
	"Delacroix", "Obuya", "Halvorsen", "Quispe", "Amari", "Zielinski", "Park", "Navarro",
	"Eriksen", "Banerjee", "Lombardi", "Yilmaz", "Fontaine", "Achterberg", "Mwangi", "Sorensen",
}

// Hair are the colors of hair of the pool.
var Hair = [8]Color{
	{R: 28, G: 22, B: 20},    // black
	{R: 72, G: 48, B: 32},    // dark brown
	{R: 120, G: 80, B: 48},   // brown
	{R: 168, G: 62, B: 34},   // red
	{R: 214, G: 170, B: 84},  // blond
	{R: 150, G: 150, B: 154}, // gray
	{R: 232, G: 232, B: 236}, // white
	{R: 58, G: 96, B: 170},   // dyed blue
}
