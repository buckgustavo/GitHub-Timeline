package casodeuso

import (
	"sort"

	"github-timeline/internal/dominio/entidade"
	"github-timeline/internal/dominio/porta"
)

type BuscarTimelineUseCase struct {
	githubPorta porta.GithubPorta
}

func NovoBuscarTimeline(githubPorta porta.GithubPorta) *BuscarTimelineUseCase {
	return &BuscarTimelineUseCase{githubPorta: githubPorta}
}

func (uc *BuscarTimelineUseCase) Executar(usuario string) (entidade.ResultadoTimeline, error) {
	if usuario == "" {
		return entidade.ResultadoTimeline{}, &porta.ErroGithub{Codigo: 400, Mensagem: "nome de usuário não pode ser vazio"}
	}

	repos, err := uc.githubPorta.BuscarRepositorios(usuario)
	if err != nil {
		return entidade.ResultadoTimeline{}, err
	}

	sort.Slice(repos, func(i, j int) bool {
		return repos[i].CriadoEm.After(repos[j].CriadoEm)
	})

	return entidade.NovoResultadoTimeline(usuario, repos), nil
}
