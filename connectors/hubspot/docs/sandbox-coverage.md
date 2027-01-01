# Cobertura contra sandbox

A HubSpot oferece Developer Test Accounts gratuitas no portal de desenvolvedores usando o mesmo host (`https://api.hubapi.com`), diferenciadas pelo token da conta de teste.

Para rodar o teste opcional de fumaça contra uma conta de teste:

```bash
export HUBSPOT_SANDBOX_ACCESS_TOKEN="pat-na1-token-da-conta-de-teste"
make test-sandbox
```

Todo o desenvolvimento e a suíte padrão (`make check`, `make cover`) rodam 100% offline com `net/http/httptest` e `hubspottest`, sem credenciais nem chamadas à API real.
