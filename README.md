# GitHub Timeline

Aplicacao web em Go que gera uma timeline visual do historico de repositorios publicos de qualquer usuario do GitHub.

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat&logo=go)

## Funcionalidades

- Busca repositorios publicos via GitHub REST API v3
- Timeline vertical ordenada por data de criacao
- Resumo de repositorios por ano
- Exibe nome, descricao, linguagem, estrelas e data de cada repo
- Mensagem de aviso para usuario invalido

## Arquitetura

Clean Architecture com separacao em camadas:

```
internal/
├── dominio/
│   ├── entidade/   # Repositorio, ResultadoTimeline
│   └── porta/      # interface GithubPorta + tipos de erro
├── casodeuso/      # BuscarTimelineUseCase
├── infra/github/   # cliente HTTP da API do GitHub
└── apresentacao/
    ├── handler/    # HTTP handler
    └── templates/  # HTML + CSS
```

A camada de dominio nao depende de nenhuma camada externa. A infra implementa a porta definida no dominio.

## Como rodar

**Requisitos:** Go 1.22+

```bash
git clone <repo-url>
cd github-timeline
go run cmd/servidor/main.go
```

Acesse `http://localhost:8080`, digite um usuario do GitHub e clique em **Gerar Timeline**.

## API utilizada

[GitHub REST API v3](https://docs.github.com/en/rest/repos/repos#list-repositories-for-a-user) -- endpoint publico, sem autenticacao necessaria para leitura de repos publicos.

> Limite da API sem token: 60 requisicoes/hora por IP.
