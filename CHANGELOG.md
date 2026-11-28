# Changelog

## 2026-11-28

- Autenticação JWT por tulha (household): cadastro/login por email+senha, criação/entrada em tulha por código de convite, papéis dono/membro. Toda rota de dados agora exige token + tulha, escopada por `household_id`.
- Workflow de deploy automático via GitHub Actions, acionado por SSH num usuário dedicado na VM (o Dokploy ali não expõe API/dashboard público).
- Correção: o preflight de CORS não liberava o header `Authorization`, derrubando toda chamada autenticada feita por um navegador real (testes via `curl` não reproduziam o problema, já que `curl` não aplica CORS).
- Correção: o middleware de autenticação agora revalida a associação (`Membership`) no banco a cada request em vez de confiar nos claims do token — um membro removido perde o acesso na hora, em vez de manter o token válido até os 30 dias de expiração.
- Tokens de API pessoais (`POST/GET/DELETE /auth/tokens`), formato `tulha_<40 hex>`, pra integrações de longa duração (ex.: o MCP remoto) sem depender do JWT de 30 dias da sessão do app. `RequireAuth` aceita os dois formatos e aplica a mesma revalidação de `Membership` em qualquer um deles.
