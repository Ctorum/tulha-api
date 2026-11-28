# tulha-api

Convenção do projeto: sem comentários no código. O código deve ser autoexplicativo — nomes de função, tipo e variável carregam o significado. Não reintroduza comentários explicativos em código novo; se uma lógica parecer exigir uma nota, é sinal de que ela deveria ser extraída para uma função com nome melhor, não de que falta um comentário.

## Autenticação e household scoping

JWT (HS256). `JWT_SECRET` precisa ter pelo menos 32 caracteres — `MustInitJWT` encerra o processo no boot se for menor ou estiver vazio (gere com `openssl rand -hex 32`). O token expira em 30 dias e carrega `household_id`/`role`, mas **`RequireAuth` nunca confia nesses claims**: a cada request ele consulta a `Membership` atual do usuário no banco e usa esse valor. Isso significa que remover um membro, ou excluir a tulha, revoga o acesso na hora — não só quando o token expirar.

Toda rota de dados (`/items`, `/list`, `/events`, `/consumption`, `/state`) exige `RequireAuth()` + `RequireHousehold()`, e todo handler filtra por `household_id` vindo só do contexto (nunca de input do cliente). Isso é um invariante de segurança, não uma escolha de estilo — qualquer rota nova que leia ou escreva dado de usuário precisa seguir o mesmo padrão.

`items`/`shopping`/`events` protegem upserts com `ON CONFLICT ... WHERE household_id = ?`: um TypeID gerado no cliente que colida com o de outra tulha nunca sobrescreve nem vaza o dado alheio (a chamada simplesmente não afeta nenhuma linha, e o handler responde 409).

## Tokens de API pessoais

Além do JWT de login (30 dias, pensado pra sessão do app), `POST /auth/tokens` gera um token de longa duração pro próprio usuário usar em integrações (ex.: o MCP remoto) — formato `tulha_<40 hex>`, só o `ApiToken.TokenHash` (SHA-256) fica salvo, o valor bruto só aparece uma vez, na resposta do create. `RequireAuth` reconhece os dois formatos pelo prefixo (`tulha_` → API token; qualquer outra coisa → JWT) e, em qualquer um dos casos, resolve `household_id`/`role` do mesmo jeito — consultando a `Membership` atual, nunca cacheada em lugar nenhum. Revogar um token (`DELETE /auth/tokens/:id`) corta o acesso na próxima request, sem esperar expiração nenhuma, porque não existe cache: cada request bate no banco pra achar o token pelo hash.

## Deploy

A VM roda Dokploy sem API nem dashboard expostos publicamente (só `127.0.0.1:3000`). Por isso o deploy automático não usa webhook: `.github/workflows/deploy.yml` faz SSH, a cada push em `main`, num usuário dedicado (`tulha-api-deploy`) cujo forced command fala direto com a API do Dokploy pra apontar a branch, disparar o build e conferir `GET /health` no final.

`DATABASE_DSN` em produção **precisa** usar o pooler de sessão do Supabase (porta `5432`), nunca o pooler de transação (porta `6543`): o GORM roda com `PrepareStmt: true`, e isso quebra contra pgbouncer em modo transação (`prepared statement already exists`). Isso já aconteceu uma vez.
