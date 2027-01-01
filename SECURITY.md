# Política de Segurança

## Reportando vulnerabilidades

A segurança dos projetos que utilizam o `promovaweb/go-sdk` é prioridade.

Caso encontre uma vulnerabilidade de segurança — especialmente relacionada a criptografia (`vault`), isolamento multi-tenant (`tenant`) ou propagação de identidade (`identity`) — **não abra uma issue pública**.

Envie um relato privado diretamente à equipe de engenharia da Promovaweb pelo canal de segurança interno ou por e-mail para `security@promovaweb.com.br`, contendo:

- Descrição clara do problema e impacto potencial;
- Módulo e versão afetados;
- Passos para reprodução ou prova de conceito;
- Sugestão de correção, se houver.

## Processo de resposta

1. Confirmaremos o recebimento do relato em até 2 dias úteis.
2. Avaliaremos a severidade e trabalharemos em uma correção priorizada.
3. Publicaremos uma nova versão corrigida com aviso no `CHANGELOG.md`.

## Boas práticas esperadas

- Nunca commite chaves, tokens, senhas ou arquivos `.env` no repositório.
- Utilize `vault.Mask()` ao registrar credenciais em logs ou interfaces.
- Mantenha o comportamento *fail-closed* em validações de tenant e autenticação.
