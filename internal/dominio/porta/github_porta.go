package porta

import "github-timeline/internal/dominio/entidade"

type GithubPorta interface {
	BuscarRepositorios(usuario string) ([]entidade.Repositorio, error)
}

var ErrUsuarioNaoEncontrado = &ErroGithub{Codigo: 404, Mensagem: "usuário não encontrado no GitHub"}
var ErrRateLimitExcedido = &ErroGithub{Codigo: 403, Mensagem: "limite de requisições da API excedido"}

type ErroGithub struct {
	Codigo   int
	Mensagem string
}

func (e *ErroGithub) Error() string {
	return e.Mensagem
}
