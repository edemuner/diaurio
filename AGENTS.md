# Como trabalhar no DiÁUrio

Ao retomar o projeto, leia o [estado atual](docs/STATUS.md) e siga a [skill diaurio](.agents/skills/diaurio/SKILL.md). Confira as alterações locais com `git status` e os commits recentes com `git log -5 --oneline`.

A implementação depende da aprovação do usuário. Consulte o [registro de decisões](docs/decisoes.md) para distinguir propostas de escolhas aprovadas.

Mantenha a documentação em português brasileiro em `docs/`. Atualize o estado ao concluir uma etapa ou mudar uma pendência. Registre as verificações realizadas e os próximos passos. Confira os links locais ao mover documentos e execute os testes pertinentes ao que mudou.

## Commits

Use Conventional Commits nos novos commits do projeto. Escreva o tipo em inglês e a descrição em português brasileiro. O escopo é opcional. Exemplos válidos incluem `feat(familia): adiciona convites`, `fix: corrige a conexão com o banco` e `docs: atualiza o guia local`. Sinalize mudanças incompatíveis com `!` antes dos dois-pontos ou com um rodapé `BREAKING CHANGE:`.

Ao concluir cada fase, execute os testes pertinentes, atualize a documentação, revise os arquivos e faça commit de todo o trabalho pronto. Faça push para a branch acompanhada em origin e confirme que o remoto recebeu os commits. Se o envio falhar, informe a pendência. Mantenha credenciais, dados familiares, fotos e backups fora do Git.
