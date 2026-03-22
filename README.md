# FullCycle Auction Project

Projeto de leilões (Auction) com a funcionalidade de **Fechamento Automático** configurável.
Este projeto foi desenvolvido como parte do lab de concorrência em Go.

## Requisitos

- [Docker](https://www.docker.com/) e [Docker Compose](https://docs.docker.com/compose/)
- [Go 1.20+](https://go.dev/) (para desenvolvimento local)

## Configuração do Tempo do Leilão

A duração do leilão pode ser definida usando a variável de ambiente `AUCTION_DURATION`. O formato segue a mesma especificação de [time.ParseDuration](https://pkg.go.dev/time#ParseDuration) do Go (ex: `30s`, `1m`, `5m`).

Essa variável já está configurada no arquivo base do projeto, localizado em:
`cmd/auction/.env`

Caso essa variável não seja definida, o leilão usará um valor padrão (ex: 5 minutos).

## Executando o Projeto com Docker

O projeto foi totalmente configurado para rodar através do Docker Compose. Apenas rode o seguinte comando na raiz do projeto:

```bash
docker-compose up -d --build
```

Este comando irá subir:
- A aplicação (disponível na porta `8080`)
- O banco de dados MongoDB (porta `27017`)

## Testes Automatizados

O sistema conta com um teste de integração (`create_auction_test.go`) que valida que o leilão tem seu status atualizado de `Active` para `Completed` após a passagem do tempo configurado sem nenhuma intervenção.

Para rodar os testes:
1. Garanta que o banco MongoDB está rodando localmente (pode ser subindo apenas o serviço no docker-compose).
2. Execute o comando:

```bash
go test ./internal/infra/database/auction -v
```

*Obs: Se o MongoDB não estiver sendo executado, o teste de integração identificará e será "skipado" automaticamente.*
