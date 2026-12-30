# AI Usage Tracker

### Monitoramento de consumo de ferramentas de IA para desenvolvimento

## Sobre o projeto

O AI Usage Tracker é uma aplicação desenvolvida como parte de um desafio técnico de Engenharia de TI. A proposta é construir uma solução simplificada para acompanhar o consumo de ferramentas de inteligência artificial utilizadas no desenvolvimento de software, como Devin, GitHub Copilot e Amazon Bedrock.

A aplicação permite registrar eventos de consumo, consultar o histórico de utilização por desenvolvedor e visualizar um resumo mensal com informações de custo, quantidade de eventos e utilização por ferramenta.

O projeto foi construído com uma API em Go, frontend em Angular e DynamoDB executado localmente por meio do LocalStack.

## Arquitetura da solução

A aplicação foi organizada em três componentes principais:

| Componente | Responsabilidade | Tecnologia |
|---|---|---|
| Frontend | Exibir os dados de consumo e permitir consultas por desenvolvedor e mês | Angular |
| Backend | Receber eventos, validar informações, consultar dados e calcular indicadores | Go |
| Banco de dados | Armazenar os eventos de consumo | DynamoDB + LocalStack |

O fluxo de escrita acontece por meio de requisições HTTP para a API. Após a validação, os eventos são armazenados no DynamoDB.

Na leitura, o Angular consulta os endpoints do backend, que recupera as informações do banco e disponibiliza os dados para o dashboard.

O Docker Compose é utilizado para inicializar os serviços de forma integrada.

## Tecnologias utilizadas

- **Go:** desenvolvimento da API REST e regras de negócio.
- **Angular e TypeScript:** construção da interface e integração com a API.
- **DynamoDB:** armazenamento dos eventos.
- **LocalStack:** simulação local dos serviços AWS.
- **AWS SDK for Go v2:** comunicação entre a API e o DynamoDB.
- **Docker e Docker Compose:** configuração e inicialização do ambiente.
- **HTML e CSS:** estrutura e estilização do dashboard.

## Como executar o projeto

### Pré-requisitos

Para executar a aplicação, é necessário ter instalado:

- Docker Desktop
- Docker Compose
- Git (caso o projeto seja clonado)

### Configuração do ambiente

O projeto utiliza um arquivo `.env` na raiz para configurar o token do LocalStack.

A variável esperada é:

```env
LOCALSTACK_AUTH_TOKEN=seu_token
```

O arquivo `.env` não deve ser compartilhado no repositório, pois contém uma informação de configuração privada.

### Inicializando a aplicação

Na raiz do projeto, execute:

```bash
docker compose up --build -d
```

O comando realiza o build das imagens e inicializa os três serviços.

Após a inicialização, os endereços são:

| Serviço | Endereço |
|---|---|
| Frontend | http://localhost:4200 |
| API | http://localhost:8080 |
| LocalStack | http://localhost:4566 |

Para verificar os containers:

```bash
docker compose ps
```

Para encerrar a aplicação:

```bash
docker compose down
```

A tabela `AIUsageEvents` é criada automaticamente durante a inicialização do LocalStack, por meio do script localizado em `localstack/init/ready.d`.

## API

A API disponibiliza quatro endpoints principais.

### 1. Health Check

**GET `/health`**

Verifica se a API está disponível e se consegue acessar o DynamoDB.

Exemplo:

```bash
curl http://localhost:8080/health
```

Quando os serviços estão disponíveis, a API retorna HTTP 200.

### 2. Registrar evento de consumo

**POST `/events`**

Recebe um evento, realiza as validações e persiste os dados no DynamoDB.

Exemplo de requisição:

```json
{
  "event_id": "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
  "developer_id": "dev-123",
  "tool": "devin",
  "quantity": 12.5,
  "cost_usd": 28.13,
  "timestamp": "2026-12-15T10:30:00Z"
}
```

Regras de validação:

- `event_id`: obrigatório e deve ser um UUID válido.
- `developer_id`: obrigatório e não pode estar vazio.
- `tool`: deve ser `devin`, `copilot` ou `bedrock`.
- `quantity`: deve ser maior que zero.
- `cost_usd`: deve ser maior ou igual a zero.
- `timestamp`: obrigatório, em formato ISO-8601 e não pode estar no futuro.

A API retorna HTTP 201 quando o evento é salvo e HTTP 400 quando são identificados erros de validação.

### 3. Consultar eventos por desenvolvedor

**GET `/developers/{developer_id}/events?limit=20`**

Retorna os eventos associados a um desenvolvedor, organizados do mais recente para o mais antigo.

Exemplo:

```bash
curl "http://localhost:8080/developers/dev-123/events?limit=20"
```

O limite padrão é de 20 registros e o máximo permitido é 100.

### 4. Consultar resumo mensal

**GET `/developers/{developer_id}/summary?month=YYYY-MM`**

Retorna os indicadores de consumo de um desenvolvedor em determinado mês.

Exemplo:

```bash
curl "http://localhost:8080/developers/dev-123/summary?month=2026-12"
```

O resumo contém:

- Total de eventos registrados.
- Custo total em dólares.
- Quantidade consumida por ferramenta.
- Custo por ferramenta.
- Data da última atividade.

Caso o parâmetro `month` não seja informado, a API considera o mês atual em UTC.

## Modelagem do DynamoDB

Foi criada a tabela `AIUsageEvents`, com uma chave composta:

| Chave | Atributo | Tipo |
|---|---|---|
| Partition Key | developer_id | String |
| Sort Key | timestamp | String |

Os demais atributos armazenados são:

- `event_id`
- `tool`
- `quantity`
- `cost_usd`

### Justificativa da modelagem

A escolha da chave composta foi feita considerando as principais consultas necessárias para a aplicação.

O `developer_id` como Partition Key permite agrupar os eventos de cada desenvolvedor. Já o `timestamp` como Sort Key permite organizar os registros cronologicamente e consultar os eventos mais recentes primeiro.

Como o timestamp é armazenado em formato ISO-8601, também é possível utilizar seu prefixo `YYYY-MM` para recuperar os eventos de determinado mês.

Essa modelagem atende às consultas previstas para o escopo atual, sem a necessidade de percorrer toda a tabela para buscar os eventos de um desenvolvedor.

## Dashboard

A interface foi desenvolvida em Angular e apresenta uma visão consolidada do consumo de ferramentas de IA.

O usuário pode informar o identificador do desenvolvedor e selecionar o mês que deseja consultar.

O dashboard apresenta:

- Custo total do período.
- Quantidade total de eventos.
- Data da última atividade.
- Detalhamento do consumo por ferramenta.
- Lista dos eventos mais recentes.

A integração entre frontend e backend acontece por meio de requisições HTTP utilizando o `HttpClient` do Angular.

Para permitir essa comunicação durante a execução local, o backend possui configuração de CORS liberando a origem `http://localhost:4200`.

## Seed de dados

Para facilitar a demonstração, foi criado o script `scripts/seed.ps1`, que realiza o envio de eventos para a API.

O script contempla:

- Mais de 15 eventos válidos.
- Três identificadores de desenvolvedores.
- As três ferramentas previstas no desafio.
- Eventos distribuídos em mais de um mês.
- Três tentativas de envio de eventos inválidos.

Para executar no PowerShell, a partir da raiz do projeto:

```powershell
.\scripts\seed.ps1
```

A utilização de PowerShell foi uma adaptação para o ambiente Windows utilizado durante o desenvolvimento.

## Testes

Foram implementados testes unitários para verificar comportamentos importantes da aplicação.

### Backend

Na pasta `backend`, execute:

```bash
go test ./...
```

Os testes contemplam:

- Validação de eventos.
- Rejeição de quantidade inválida.
- Cálculo do resumo mensal, incluindo total de eventos, custo e consolidação por ferramenta.

### Frontend

Na pasta `frontend`, execute:

```bash
npx ng test --watch=false
```

Os testes verificam a criação do componente principal e a inicialização dos valores padrão do dashboard, além de um teste do serviço.

## Decisões técnicas e pontos de atenção

Durante o desenvolvimento, algumas decisões foram tomadas considerando o escopo e o tempo disponível para a entrega.

**Separação entre frontend e backend:** a API concentra as regras de validação, persistência e cálculo dos indicadores. O Angular fica responsável pela apresentação e interação com os dados.

**Uso do LocalStack:** a escolha permite trabalhar com a estrutura do DynamoDB localmente, sem depender de uma infraestrutura AWS real.

**Chave composta no DynamoDB:** foi escolhida para atender às consultas por desenvolvedor e período, evitando uma modelagem baseada em leitura integral da tabela.

**Docker Compose:** permite inicializar os serviços em conjunto, facilitando a execução e demonstração da aplicação.

**CORS:** foi configurado no backend para permitir a comunicação entre a aplicação Angular e a API em portas diferentes.

## Limitações e melhorias futuras

Alguns pontos ficaram como oportunidades de evolução:

- **Configuração:** o endpoint do DynamoDB utiliza variável de ambiente, mas o nome da tabela e a porta da API ainda estão definidos diretamente no código.
- **Formato dos erros:** a validação retorna as mensagens encontradas, mas pode evoluir para uma estrutura padronizada com o nome do campo e sua respectiva mensagem.
- **Paginação:** a listagem possui limite de registros, mas ainda não implementa paginação por cursor.
- **Eventos duplicados:** não existe uma validação completa de duplicidade baseada no `event_id`.
- **Precisão monetária:** os cálculos utilizam `float64`. Uma evolução seria adotar um tipo decimal para evitar pequenas diferenças de representação numérica.
- **Tratamento de estados no frontend:** a interface pode evoluir com estados visuais mais completos para carregamento, falha na comunicação e ausência de dados.
- **Observabilidade:** os logs podem ser ampliados para registrar todas as requisições, com informações estruturadas e maior facilidade de rastreamento.
- **Testes de integração:** seria interessante ampliar a cobertura com testes envolvendo a API e o LocalStack em execução.

Esses pontos foram identificados como melhorias para uma próxima evolução, sem comprometer o objetivo principal da versão entregue.

## Uso de Inteligência Artificial durante o desenvolvimento

Durante a construção do projeto, utilizei o ChatGPT como ferramenta de apoio ao aprendizado e ao desenvolvimento.

Como algumas tecnologias do desafio, principalmente Go, DynamoDB e LocalStack, eram novas ou menos familiares para mim, utilizei a ferramenta para entender conceitos, esclarecer dúvidas sobre a arquitetura e compreender melhor o funcionamento das integrações.

Também utilizei o ChatGPT como apoio na investigação de erros durante a implementação, na análise de alternativas técnicas e na revisão de partes do código e da documentação.

O uso da ferramenta aconteceu de forma iterativa: eu apresentava dúvidas ou problemas encontrados, analisava as explicações e sugestões, aplicava as alterações no ambiente de desenvolvimento e verificava os resultados por meio da execução da aplicação e dos testes.

A ferramenta foi utilizada como suporte, principalmente para acelerar o aprendizado e ajudar a superar dificuldades técnicas durante o desenvolvimento. Procurei acompanhar as implementações e validar o comportamento do que foi construído, mantendo o foco em entender as decisões tomadas e conseguir explicar a solução.

## Considerações finais

O desenvolvimento do AI Usage Tracker foi uma oportunidade de trabalhar com uma arquitetura envolvendo frontend, backend e persistência de dados, além de explorar tecnologias e ferramentas utilizadas em ambientes de engenharia de software.

O resultado é uma aplicação funcional que permite registrar eventos de consumo, consultar informações armazenadas no DynamoDB e visualizar indicadores por desenvolvedor e período.

Além da implementação, o desafio também envolveu aprendizado, investigação de problemas e tomada de decisões considerando os requisitos e o tempo disponível.