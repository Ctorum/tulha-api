package items

var Places = []string{"armario", "geladeira", "freezer"}

var Sections = []string{
	"Hortifrúti", "Padaria", "Laticínios", "Carnes e ovos", "Mercearia",
	"Bebidas", "Congelados", "Limpeza", "Higiene",
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func ValidPlace(v string) bool   { return contains(Places, v) }
func ValidSection(v string) bool { return contains(Sections, v) }
