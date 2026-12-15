# DiÁUrio • escopo solicitado em 15/12/2026

Dois responsáveis com contas próprias cuidam inicialmente de três cães. O produto deve aliviar a carga de memória e permitir consultar rapidamente o que aconteceu, quando, com qual cão e por quem. Quantidades de pessoas e cães são variáveis.

## MVP e evolução por domínio

| Domínio | Primeira entrega | Evolução solicitada |
|---|---|---|
| Família | Autenticação individual, criar grupo, convidar, compartilhar dados e histórico, atribuir tarefas, sincronizar, avisar conclusões, alertar duplicidade e proteger confirmações simultâneas | Refinar preferências de avisos |
| Perfis | Nome, foto, raça, nascimento e idade calculada, sexo, castração, peso, alergias, condições, restrições alimentares e notas | Gráfico e consulta da série de peso |
| Rotina | Alimentação com quantidade, passeios e medicamentos. Registrar cão, tipo, instante, responsável e notas opcionais. Seleção múltipla para refeição e passeio | Exercícios, banho, tosa, escovação dental, comportamento, sintomas e ocorrências incomuns. Mostrar último banho |
| Saúde | Medicamentos, dose, unidade, frequência, duração, lembretes e histórico de administrações | Consultas e retornos, vacinas, vermífugos, antipulgas e carrapatos, doenças, procedimentos, receitas, exames e documentos |
| Agenda | Tarefas únicas e recorrentes, responsável, antecedência, adiar, concluir, histórico e push | Calendário completo com filtros por cão, responsável e categoria |
| Finanças | Despesa, data, categoria, pagador, cães e total mensal | Recorrência, comprovantes, relatórios mensais e anuais, totais por cão e categoria, média mensal, gráficos e comparação de períodos |
| Estoque | Fora do MVP | Rações, remédios, petiscos, higiene e outros. Produtos, lotes, quantidades, unidades, compra, validade, preços, consumos, baixa automática, duração estimada, estoque baixo e previsão de compra |
| Hoje | Cartões por cão, ações rápidas, últimos cuidados, pendências, atrasos, conclusões, compromissos, medicamentos, alertas e gasto mensal | Incorporar vacinas e estoque baixo |

Categorias iniciais de despesa incluem ração, petiscos, medicamentos, consultas veterinárias, vacinas, exames, banhos e tosas, brinquedos, acessórios e outros.

## Requisitos transversais

- Web responsiva instalável no celular, pt-BR, BRL, DD/MM/AAAA, 24 horas e sistema métrico. Temas claro e escuro, fotos, ícones com rótulos, acessibilidade e estados compreensíveis sem depender da cor.
- Go como linguagem principal e backend, monólito modular por domínio, banco relacional preferencialmente PostgreSQL, API HTTP documentada, validação no servidor, erros tratados, autenticação e autorização por família.
- Persistência, migrações, logs estruturados, testes automatizados, variáveis de ambiente, Docker e Compose para desenvolvimento e implantação, backup, restauração, exportação e guia local. Preferir software livre e evitar serviços pagos obrigatórios.
- Repositório próprio no GitHub e documentação viva. Implementação condicionada à aprovação do plano.
