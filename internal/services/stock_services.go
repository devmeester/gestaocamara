package services

import "gestaocamara/internal/models"

var Camara = models.NovaCamara()

func InserirLote(lote models.Lote) (int, int, int, bool) {
	for i := range Camara.Racks {
		for j := range Camara.Racks[i].Andares {
			andar := &Camara.Racks[i].Andares[j]
			for k := range andar.Prateleiras {
				prateleira := &andar.Prateleiras[k]
				if len(prateleira.Lotes) < andar.CapacidadeLotesPrateleira {
					prateleira.Lotes = append(prateleira.Lotes, lote)
					return i, j, k, true
				}
			}
		}
	}
	return -1, -1, -1, false
}

func BuscarLote(id string) (int, int, int, int, bool) {
	for i := range Camara.Racks {
		for j := range Camara.Racks[i].Andares {
			for k := range Camara.Racks[i].Andares[j].Prateleiras {
				for l, lote := range Camara.Racks[i].Andares[j].Prateleiras[k].Lotes {
					if lote.ID == id {
						return i, j, k, l, true
					}
				}
			}
		}
	}
	return -1, -1, -1, -1, false
}

func RemoverLote(id string) bool {
	if rack, andar, prat, lote, ok := BuscarLote(id); ok {
		lista := &Camara.Racks[rack].Andares[andar].Prateleiras[prat].Lotes
		*lista = append((*lista)[:lote], (*lista)[lote+1:]...)
		return true
	}
	return false
}

func ListarLotes() []models.Lote {
	lotes := []models.Lote{}
	for _, rack := range Camara.Racks {
		for _, andar := range rack.Andares {
			for _, prateleira := range andar.Prateleiras {
				lotes = append(lotes, prateleira.Lotes...)
			}
		}
	}
	return lotes
}
