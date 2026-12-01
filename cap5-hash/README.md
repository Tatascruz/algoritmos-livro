# Entendendo Algoritmos - Capítulo 5

Este capítulo traz a implementação dos conceitos estudados no Capítulo 5 do livro *Entendendo Algoritmos*: as **tabelas hash**, que em Go são os `map`.

## Tabela hash

Uma tabela hash guarda pares de **chave → valor** e permite achar um valor direto pela chave, sem percorrer a lista inteira.

- Busca, inserção e remoção: **O(1)** em média
- Útil para consultas rápidas, para evitar duplicados e para contar ou agrupar dados

## Agenda de telefones

Uma agenda simples com `map[string]int`: o nome é a chave e o telefone é o valor. A consulta (`agenda["Flavia"]`) vai direto ao valor.

## Cadastro de usuários com JSON

Um CRUD completo de usuários, usando um `map` como "banco de dados" em memória:

- **Cadastrar**, **buscar**, **atualizar**, **remover** e **listar** usuários
- A chave é o nome normalizado (minúsculas e sem espaços nas pontas), para não duplicar "Maria" e "maria "
- Os dados são salvos em `usuarios.json` (pacote `encoding/json`) e carregados quando o programa inicia
- Organizado com uma `struct` (`SistemaUsuarios`) e métodos

## Verificação de voto

Exemplo clássico do livro: o `map[string]bool` registra quem já votou. Ao chegar um eleitor, a consulta é imediata: se já votou, é barrado; se não, ele vota e é registrado.

## Arquivos

| Arquivo | O que faz |
|---|---|
| `agenda_hash.go` | Agenda de telefones com `map` |
| `usuarios_crud_json.go` | CRUD de usuários com `map` e persistência em JSON |
| `verificacao_voto.go` | Controle de eleitores que já votaram |

## Como rodar

Entre na pasta antes, para o `usuarios.json` ser criado no lugar certo:

```bash
cd cap5-hash
go run usuarios_crud_json.go
```

## Aprendizado

- Como funciona uma tabela hash e por que a busca é tão rápida
- Uso de `map` em Go (criar, consultar, atualizar e remover)
- Evitar duplicados usando a chave
- Salvar e carregar dados em arquivo JSON

---

Projeto criado para fortalecer o raciocínio algorítmico e os fundamentos para backend.