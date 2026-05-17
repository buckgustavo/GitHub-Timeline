package handler

import (
	"html/template"
	"net/http"
	"sort"

	"github-timeline/internal/casodeuso"
	"github-timeline/internal/dominio/porta"
)

type TimelineHandler struct {
	useCase *casodeuso.BuscarTimelineUseCase
	tmpl    *template.Template
}

func NovoTimelineHandler(useCase *casodeuso.BuscarTimelineUseCase, tmpl *template.Template) *TimelineHandler {
	return &TimelineHandler{useCase: useCase, tmpl: tmpl}
}

type dadosPagina struct {
	Usuario      string
	Repositorios interface{}
	ResumoPorAno []itemResumo
	Erro         string
	Total        int
}

type itemResumo struct {
	Ano       int
	Quantidade int
}

func (h *TimelineHandler) Index(w http.ResponseWriter, r *http.Request) {
	dados := dadosPagina{}

	if r.Method == http.MethodPost {
		usuario := r.FormValue("usuario")
		dados.Usuario = usuario

		resultado, err := h.useCase.Executar(usuario)
		if err != nil {
			if e, ok := err.(*porta.ErroGithub); ok {
				dados.Erro = e.Mensagem
			} else {
				dados.Erro = "erro ao buscar dados do GitHub"
			}
		} else {
			dados.Repositorios = resultado.Repositorios
			dados.Total = len(resultado.Repositorios)

			anos := make([]int, 0, len(resultado.ResumoPorAno))
			for ano := range resultado.ResumoPorAno {
				anos = append(anos, ano)
			}
			sort.Sort(sort.Reverse(sort.IntSlice(anos)))

			for _, ano := range anos {
				dados.ResumoPorAno = append(dados.ResumoPorAno, itemResumo{
					Ano:        ano,
					Quantidade: resultado.ResumoPorAno[ano],
				})
			}
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.tmpl.Execute(w, dados)
}
