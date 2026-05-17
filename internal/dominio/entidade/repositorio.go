package entidade

import "time"

type Repositorio struct {
	Nome       string
	Descricao  string
	CriadoEm  time.Time
	URL        string
	Linguagem  string
	Estrelas   int
}

type ResultadoTimeline struct {
	Usuario      string
	Repositorios []Repositorio
	ResumoPorAno map[int]int
}

func NovoResultadoTimeline(usuario string, repos []Repositorio) ResultadoTimeline {
	resumo := make(map[int]int)
	for _, r := range repos {
		ano := r.CriadoEm.Year()
		resumo[ano]++
	}
	return ResultadoTimeline{
		Usuario:      usuario,
		Repositorios: repos,
		ResumoPorAno: resumo,
	}
}
