# Entendendo Algoritmos - Capítulo 1

Este projeto contém a implementação dos conceitos estudados no Capítulo 1 do livro *Entendendo Algoritmos*.

## Busca Linear

A busca linear percorre a lista item por item até encontrar o elemento desejado.

- Complexidade : **O(n)**
- Pode precisar verificar todos os elementos.

## Busca Binária

A busca binária funciona apenas em listas ordenadas.

Ela reduz o problema pela metade a cada etapa.

- Complexidade : **O(log n)**
- Muito mais eficiente para grandes volumes de dados.

## Comparação

Foram implementados :

- Busca linear com contador de tentativas
- Busca binária com contador de tentativas
- Versão para inteiros
- Versão para nomes (strings)

## Aprendizado

- Importância da ordenação
- Diferença entre O(n) e O(log n)
- Impacto da complexidade em escala
- Quando usar cada estratégia

---

## Notação Big O

Big O é uma notação usada para descrever como o tempo de execução de um algoritmo 
cresce conforme o tamanho da entrada aumenta.

- Busca Linear -> O(n)
- Busca Binária -> O(log n)

A busca binária é mais eficiente em grandes volumes de dados porque reduz pela metade a cada etapa.

---

Projeto criado para fortalecer raciocínio alagoritmo e fundamentos para backend.