package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github-timeline/internal/dominio/entidade"
	"github-timeline/internal/dominio/porta"
)

type respostaRepo struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	HTMLURL     string    `json:"html_url"`
	Language    string    `json:"language"`
	Stargazers  int       `json:"stargazers_count"`
	Fork        bool      `json:"fork"`
	Private     bool      `json:"private"`
}

type ClienteGithub struct {
	httpClient *http.Client
	baseURL    string
}

func NovoClienteGithub() *ClienteGithub {
	return &ClienteGithub{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    "https://api.github.com",
	}
}

func (c *ClienteGithub) BuscarRepositorios(usuario string) ([]entidade.Repositorio, error) {
	var todos []entidade.Repositorio
	pagina := 1

	for {
		url := fmt.Sprintf("%s/users/%s/repos?type=public&sort=created&per_page=100&page=%d", c.baseURL, usuario, pagina)

		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github.v3+json")
		req.Header.Set("User-Agent", "github-timeline-app")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusNotFound:
			return nil, porta.ErrUsuarioNaoEncontrado
		case http.StatusForbidden:
			return nil, porta.ErrRateLimitExcedido
		case http.StatusOK:
			// continua
		default:
			return nil, &porta.ErroGithub{
				Codigo:   resp.StatusCode,
				Mensagem: fmt.Sprintf("erro na API do GitHub: status %d", resp.StatusCode),
			}
		}

		var repos []respostaRepo
		if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
			return nil, err
		}

		if len(repos) == 0 {
			break
		}

		for _, r := range repos {
			todos = append(todos, entidade.Repositorio{
				Nome:      r.Name,
				Descricao: r.Description,
				CriadoEm: r.CreatedAt,
				URL:       r.HTMLURL,
				Linguagem: r.Language,
				Estrelas:  r.Stargazers,
			})
		}

		if len(repos) < 100 {
			break
		}
		pagina++
	}

	return todos, nil
}
