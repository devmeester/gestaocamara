package models

type Lote struct {
    ID         string `json:"id"`
    Nome       string `json:"nome"`
    Stock      int    `json:"stock"`
    Observacao string `json:"observacao"`
}

type Prateleira struct {
    ID    int    `json:"id"`
    Lotes []Lote `json:"lotes"`
}

type Andar struct {
    Numero                    int          `json:"numero"`
    CapacidadeLotesPrateleira int          `json:"capacidade_lotes_prateleira"`
    Prateleiras               []Prateleira `json:"prateleiras"`
}

type Rack struct {
    Numero  int     `json:"numero"`
    Andares []Andar `json:"andares"`
}

type Camara struct {
    Racks []Rack `json:"racks"`
}

func NovaCamara() Camara {
    racks := make([]Rack, 9)
    for i := 0; i < 9; i++ {
        andares := make([]Andar, 2)
        andares[0] = Andar{Numero: 1, CapacidadeLotesPrateleira: 2, Prateleiras: make([]Prateleira, 4)}
        andares[1] = Andar{Numero: 2, CapacidadeLotesPrateleira: 3, Prateleiras: make([]Prateleira, 4)}
        for a := range andares {
            for p := 0; p < 4; p++ {
                andares[a].Prateleiras[p] = Prateleira{ID: p + 1, Lotes: []Lote{}}
            }
        }
        racks[i] = Rack{Numero: i + 1, Andares: andares}
    }
    return Camara{Racks: racks}
}
