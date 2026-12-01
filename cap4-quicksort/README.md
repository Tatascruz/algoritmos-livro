
# Entendendo Algoritmos - Capítulo 4

Este capítulo traz a implementação dos conceitos estudados no Capítulo 4 do livro *Entendendo Algoritmos*: a estratégia de **dividir para conquistar** e o **quicksort**.

## Quicksort

O quicksort ordena uma lista dividindo o problema em partes menores:

1. Escolhe um **pivô** (aqui, o primeiro elemento da lista).
2. Separa os demais em **menores** (ou iguais) e **maiores** que o pivô.
3. Aplica o quicksort, recursivamente, nas duas listas.
4. Junta tudo: menores ordenados + pivô + maiores ordenados.

O **caso base** é uma lista com menos de 2 elementos, que já está ordenada.

- Caso médio: **O(n log n)**
- Pior caso: **O(n²)** (por exemplo, quando o pivô é sempre o menor ou o maior elemento)
- O `quicksort.go` mostra no terminal cada passo: lista recebida, pivô, menores, maiores e resultado parcial.

## Mediana de três

Escolher bem o pivô evita o pior caso. A mediana de três pega o **primeiro**, o **do meio** e o **último** elemento, ordena esses três e usa o valor do meio como pivô.

Exemplo: na lista `30, 2, 18, 7, 25, 11, 4`, os candidatos são 30, 7 e 4. O pivô escolhido é o **7**.

## Busca binária recursiva

Versão recursiva da busca binária do capítulo 1:

- Se a lista está vazia, o valor não existe (caso base).
- Compara o alvo com o elemento do meio.
- Se for menor, busca na metade esquerda. Se for maior, na metade direita.

Retorna `true` se o valor foi encontrado e `false` se não foi.

- Complexidade: **O(log n)**

## Arquivos

| Arquivo | O que faz |
|---|---|
| `quicksort.go` | Quicksort com saída passo a passo |
| `mediana_de_tres.go` | Escolha do pivô pela mediana de três |
| `busca_binaria_recursiva.go` | Busca binária usando recursão |

## Aprendizado

- Dividir para conquistar: quebrar um problema em partes menores
- Recursão com caso base e caso recursivo
- Como a escolha do pivô afeta o desempenho
- Diferença entre caso médio e pior caso

---

Projeto criado para fortalecer o raciocínio algorítmico e os fundamentos para backend.