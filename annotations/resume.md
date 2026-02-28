## Neurônio Perceptron
- Um perceptron pega n entradas e transforma em uma saída
- Pesos de um perceptron servem apenas para medir a importância do output desse neurônio
- A função base para ativação de um perceptron comum é dada apenas pelo somatório de `(xn*wn) + b`
- Se retorna 0 caso o resultado seja abaixo do limite, e 1 caso o resultado seja acima do limite

## Neurônio Sigmoid
- Assim como o perceptron, o sigmoid também pega n entradas e transforma em uma saída
- Uma alternativa ao perceptron que visa tirar a binariedade do output que era 0 ou 1
- O output está no intervalo de [0,1], e.g.: 0,8674

![sigmoid_function](./img/sigmoid.png)

## Usando Redes Neurais para reconhecer números

- Quebrar a imagem em partes -- dividir para conquistar
- Dentro de cada imagem, tentar reconhecer o número individualmente
- Estarei usando uma rede neural "feed forward"
- Os dados de treino (dataset MNIST) são compostos por imagens 28x28 -> vetor de 784 dimensões
- O resultado é meramente o output de uma função `f(x) = y`, onde y é um vetor 10-dimensional -> (0,0,0,0,0,0,0,0,0,0)ˆT -- onde T é uma operação de transposição do vetor de 10 linhas do output
- Para quantificar a meta é usada a função de custo

![cost_function.png](./img/cost_function.png)

- `w` denota a coleção de pesos
- `b` denota a coleção de vieses
- `n` é o número de inputs
- `a` é o vetor de saída quando `x` é a entrada
- o somtório é aplicado em todos os dado de treino
- a notação `||v||` basicamente representa o tamanho real do vetor
- chamamos `C()` de "fórmula quadrática de custo" ou "média de erro quadrática" -- "mean squared error"
- `C(w,b)` é um valor positivo
- `C(w,b` vai se diminuindo até ˜= 0, de tal forma, quanto mais perto do output desejado, menor o custo
- Ou seja: quanto menor o custo, melhor nosso algoritmo está perfomando nas entradas -- e quanto maior, pior nosso algoritmo está performando, sendo necessário o ajuste dos pesos e vieses
- Para tornar o custo o menor possível, usaremos o algoritmo de "gradient descent"
- No gradient descent queremos que uma bolinha imaginária chegue no lugar mais em baixo possível de um plano
- Para o algoritmo funcionar corretamente, temos uma variável chamada de "learning rate", que define o tamanho do passo a ser dado no treinamento, que aplica as mudanças em w e b
- Com um learning rate muito alto, as mudanças de w e b podem ser muito drásticas, o contrário pode atrasar nosso treinamento
- Achar um learning rate ideal para o algoritmo, que se equilibre
- enquanto `ΔC` representa a variação do custo, `∇C` representa um conjunto de todas as derivadas parciais da função de custo em relação a todos os pesos w e vieses b
- `∇C ˜= ΔC * Δv` -- `∆v = (∆v1, .. ., ∆vm)ˆT`
- nabla C (`ΔC`) é basicamente um vetor que determina para a direção de subida mais íngrime, ao negativarmos essa equação estamos dizendo que queremos a direção de descida mais íngrime
- Sendo `∇C` o vetor: `∇C -= (C∂/v1, ..., C∂/vm)ˆT`
- Para um caso de duas variáveis: `∆v = −η∇C`

![gradient_descent_update.png](./img/gradient_descent_update.png)
