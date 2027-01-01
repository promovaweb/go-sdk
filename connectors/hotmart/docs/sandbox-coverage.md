# Cobertura de sandbox

Os testes automatizados do repositório rodam 100% offline com `hotmarttest` e `net/http/httptest`, sem credenciais e sem chamadas à rede.

Para executar o teste opcional contra o Sandbox real da Hotmart (`https://sandbox.hotmart.com`), configure credenciais **de Sandbox** criadas em **Ferramentas > Credenciais Developers** e execute:

```bash
export HOTMART_SANDBOX_CLIENT_ID="..."
export HOTMART_SANDBOX_CLIENT_SECRET="..."
make test-sandbox
```
