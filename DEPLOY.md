# Checklist de Deploy

Este documento descreve os recursos de infraestrutura necessários para o deploy desta aplicação.
Por favor, preencha as seções abaixo antes de solicitar o deploy para **Dev** ou **Prod**.

## 1. Persistência de Dados

- **Banco de Dados Relacional?**
    - [ ] Sim
    - [ ] Não
    - *Se sim, qual engine (Postgres, MySQL)?* `__________________`
    - *Estimativa de armazenamento inicial:* `__________________`

- **Cache / Key-Value Store (Redis)?**
    - [ ] Sim
    - [ ] Não
    - *Finalidade (ex: Sessão, Cache de query):* `__________________`

- **Storage de Arquivos (S3)?**
    - [ ] Sim
    - [ ] Não
    - *Permissões necessárias:*
        - [ ] Leitura
        - [ ] Escrita
    - *Nome dos Buckets (se já existirem):* `__________________`

## 2. Componentes da Aplicação

- **A aplicação possui API (Servidor HTTP)?**
    - [ ] Sim
    - [ ] Não
    - *Porta interna:* `3000` (ou especificar: `____`)
    - *Rota de Healthcheck:* `/health`

- **A aplicação possui Workers (Processamento em Background)?**
    - [ ] Sim
    - [ ] Não
    - *Comando de inicialização:* `__________________`
    - *Quantidade sugerida de réplicas:* `__________________`

## 3. Mensageria (Broker)

- **Vai consumir mensagens (Consumer)?**
    - [ ] Sim
    - [ ] Não
    - *Tópicos/Filas a escutar:* `__________________`

- **Vai publicar mensagens (Publisher)?**
    - [ ] Sim
    - [ ] Não
    - *Tópicos/Exchanges de destino:* `__________________`

## 4. Variáveis de Ambiente e Segredos

Verifique o `.devcontainer/application.env.sample` ou `.devcontainer/application.env.scaffold.sample`
