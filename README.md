# Tulha API

API da despensa doméstica (Go, gin, gorm, Postgres). IDs são TypeIDs (`item_`, `list_`, `evt_`) gerados no cliente.

## Banco

```sh
podman run -d --name tulha-pg --network host \
  -e POSTGRES_USER=tulha -e POSTGRES_DB=tulha -e POSTGRES_PASSWORD=<senha> \
  -v tulha-pg-data:/var/lib/postgresql \
  docker.io/library/postgres:latest -c listen_addresses=127.0.0.1
```

## Rodar

```sh
cp .env.example .env   # ajuste DATABASE_DSN
go tool air            # ou: go run .
go test ./...
```

As tabelas são criadas na inicialização (AutoMigrate). Com `SEED_DEMO=true` e a tabela de itens vazia, a casa de exemplo é inserida.

## Endpoints

`GET /health`, `GET /state`, `PUT|DELETE /items/:id`, `PUT|DELETE /list/:id`, `POST /events`, `DELETE /events/:id`,
`GET /consumption?period=week|month&count=N` (o `end` de cada bucket é inclusivo; `count` acima do máximo é limitado a 52 semanas / 24 meses).
Todas as respostas usam o envelope `{success, message, data?, detail?}`.

Para abrir a interface em outro dispositivo da rede, inclua a origem dela em `CORS_ORIGIN` (ex.: `http://10.1.14.*:3000`); origens fora da lista recebem 403 do middleware de CORS.
