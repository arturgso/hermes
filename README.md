# cgen - AI Commit Message Generator

> 🤖 A CLI tool that uses Google Gemini AI to generate Conventional Commit messages based on your git changes.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev/)

## ✨ Features

- 🎯 **AI-Powered**: Uses Google Gemini 2.5 Flash Lite to intelligently analyze diffs and commit history
- 📊 **Flexible Detail Levels**: Choose between short, standard, or detailed commit messages
- 📂 **Interactive Staging**: Select specific files to stage via an elegant TUI menu
- ⚡ **Fast & Efficient**: Built in Go for native performance
- 🔧 **Fully Configurable**: Customize AI model, prompts, behavior, and language via `.cgenrc` (supports `.commitgenrc` for compatibility)
- 📝 **Conventional Commits**: Follows conventional commit format out of the box
- ✏️ **Edit Before Commit**: Review and modify generated messages before committing
- 🧩 **Prompt Templates in JSON**: Built-in AI prompt instructions are centralized in `internal/prompts/prompts.json`

## 📋 Prerequisites

- **Go 1.25+** (or Go 1.21+)
- **Git** installed and configured
- **Google API Key** with Gemini API access ([Get one here](https://makersuite.google.com/app/apikey))

## 🚀 Installation

### Option 1: Install from Source

```bash
# Clone the repository
git clone https://codeberg.org/vexis/commitgen.git
cd commitgen

# Install
go install ./cmd/cgen

# Verify installation
cgen --help
```

### Option 2: Build and Run Locally

```bash
# Clone and build
git clone https://github.com/yourusername/commitgen.git
cd commitgen
go build -o cgen ./cmd/cgen

# Run directly
./cgen
```

## ⚙️ Configuration

### 1. Set up your API Key

```bash
# Add to your shell profile (~/.bashrc, ~/.zshrc, etc.)
export GOOGLE_API_KEY="your-gemini-api-key-here"

# Or set it temporarily
export GOOGLE_API_KEY="your-key"
```

### 2. (Optional) Create Configuration File

Create a `.cgenrc` file in your project root or home directory:

```yaml
# API Configuration
google_api_key: "your-api-key"  # Optional if set via environment

# Model Selection (default: gemini-2.5-flash-lite)
model: "gemini-2.5-flash-lite"

# Commit message language (en-US/en_us or pt-BR/pt_br)
language: "pt-BR"

# Detail level (short, standard, detailed)
detail_level: "standard"

# Stage all modified files automatically
stage_all_files: true

# Custom Prompt
prompt: |
  Analyze the following git diff and commit history. 
  Generate a Conventional Commit message following the format: type(scope): description
  
  Types: feat, fix, docs, style, refactor, test, chore
  Output only the commit message without any markdown formatting.
```

## 📖 Usage

1. **Navigate to your git repository**:
   ```bash
   cd your-git-project
   ```

2. **Run cgen**:
   ```bash
   cgen
   ```

   Or disable interactive mode:
   ```bash
   cgen --interactive=false
   ```
   In this mode, cgen applies config defaults (`language`, `detail_level`, `stage_all_files`) and commits directly.

3. **Follow the interactive workflow**:
    - **Stage files**: Choose to stage all files or select specific ones
    - **Select detail level**: Short, standard, or detailed commit message
    - **Select language**: English (en-US) or Portuguese (pt-BR)
    - **Review message**: AI generates a conventional commit message
   - **Confirm or Edit**: 
     - Press `C` to commit as-is
     - Press `E` to edit the generated message in your editor
     - Press `Q` to cancel

### Example Workflow

```bash
$ cgen
Found 3 modified/untracked files.
Stage ALL files? [Y/n]: n

# Interactive file selector appears
Select files to stage:
> [x] internal/ai/ai.go
  [x] internal/config/config.go
  [ ] README.md

# Detail level selector
Select commit message detail level:
> Short (just header)
  Standard (header + concise body)
  Detailed (header + detailed body)

Generating commit message...

--------------------------------------------------
GENERATED COMMIT MESSAGE:
feat(ai): add support for custom model configuration

Implemented flexible model selection via config file
and updated default to gemini-2.5-flash-lite
--------------------------------------------------

[C]ommit / [E]dit / [Q]uit: c
Commit successful!
```

## 🛠️ Configuration Options

| Option | Default | Description |
|--------|---------|-------------|
| `google_api_key` | `$GOOGLE_API_KEY` | Your Google Gemini API key |
| `model` | `gemini-2.5-flash-lite` | Gemini model to use |
| `language` | `pt-BR` | Commit message language (`en-US/en_us` or `pt-BR/pt_br`) |
| `detail_level` | `standard` | Detail level (`short`, `standard`, `detailed`) |
| `stage_all_files` | `true` | Stage all modified files before generating message |
| `prompt` | (from `internal/prompts/prompts.json`) | Base prompt for AI generation |

### Supported Models

- `gemini-2.5-flash-lite` (default - fast and efficient)
- `gemini-2.0-flash-exp`
- `gemini-pro`
- `gemini-1.5-pro`

## 📁 Project Structure

```
commitgen/
├── cmd/
│   └── cgen/
│       └── main.go          # CLI entry point
├── internal/
│   ├── ai/
│   │   └── ai.go            # Gemini AI integration
│   ├── config/
│   │   └── config.go        # Configuration management
│   ├── git/
│   │   └── git.go           # Git operations wrapper
│   ├── prompts/
│   │   ├── prompts.go       # Prompt loader
│   │   └── prompts.json     # Prompt templates
│   └── ui/
│       ├── confirm.go       # Commit confirmation UI
│       ├── detail_selector.go # Detail level selector
│       ├── language_selector.go # Language selector
│       └── selector.go      # File selector
├── go.mod
├── go.sum
└── README.md
```

## 📄 License

This project is licensed under the MIT License - see below for details:

```
MIT License

Copyright (c) 2026 CommitGen Contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## 📝 Changelog

### v1.0.0 (Current)
- Initial release
- AI-powered commit message generation
- Interactive file staging
- Multiple detail levels
- Configurable via YAML

---

# cgen - Gerador de Mensagens de Commit com IA

> 🤖 Ferramenta CLI que usa Google Gemini AI para gerar mensagens de commit convencionais baseadas nas suas mudanças git.

[![Licença: MIT](https://img.shields.io/badge/Licença-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Versão Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev/)

## ✨ Funcionalidades

- 🎯 **Powered by IA**: Usa Google Gemini 2.5 Flash Lite para analisar diffs e histórico de commits de forma inteligente
- 📊 **Níveis de Detalhe Flexíveis**: Escolha entre mensagens curtas, padrão ou detalhadas
- 📂 **Staging Interativo**: Selecione arquivos específicos para preparar via menu TUI elegante
- ⚡ **Rápido e Eficiente**: Construído em Go para performance nativa
- 🔧 **Totalmente Configurável**: Personalize modelo de IA, prompts, comportamento e idioma via `.cgenrc` (com suporte a `.commitgenrc` por compatibilidade)
- 📝 **Commits Convencionais**: Segue o formato de commits convencionais por padrão
- ✏️ **Edite Antes de Commitar**: Revise e modifique mensagens geradas antes de fazer commit
- 🧩 **Templates de Prompt em JSON**: Instruções de prompt da IA centralizadas em `internal/prompts/prompts.json`

## 📋 Pré-requisitos

- **Go 1.25+** (ou Go 1.21+)
- **Git** instalado e configurado
- **Chave de API do Google** com acesso à API Gemini ([Obtenha aqui](https://makersuite.google.com/app/apikey))

## 🚀 Instalação

### Opção 1: Instalar do Código Fonte

```bash
# Clone o repositório
git clone https://codeberg.org/vexis/commitgen.git
cd commitgen

# Instale
go install ./cmd/cgen

# Verifique a instalação
cgen --help
```

### Opção 2: Compilar e Executar Localmente

```bash
# Clone e compile
git clone https://github.com/yourusername/commitgen.git
cd commitgen
go build -o cgen ./cmd/cgen

# Execute diretamente
./cgen
```

## ⚙️ Configuração

### 1. Configure sua Chave de API

```bash
# Adicione ao seu perfil shell (~/.bashrc, ~/.zshrc, etc.)
export GOOGLE_API_KEY="sua-chave-api-gemini-aqui"

# Ou defina temporariamente
export GOOGLE_API_KEY="sua-chave"
```

### 2. (Opcional) Crie Arquivo de Configuração

Crie um arquivo `.cgenrc` na raiz do seu projeto ou no diretório home:

```yaml
# Configuração da API
google_api_key: "sua-chave-api"  # Opcional se definido via variável de ambiente

# Seleção de Modelo (padrão: gemini-2.5-flash-lite)
model: "gemini-2.5-flash-lite"

# Idioma da mensagem de commit (en-US/en_us ou pt-BR/pt_br)
language: "pt-BR"

# Nível de detalhe (short, standard, detailed)
detail_level: "standard"

# Prepara automaticamente todos os arquivos modificados
stage_all_files: true

# Prompt Personalizado
prompt: |
  Analise o seguinte diff git e histórico de commits.
  Gere uma mensagem de Commit Convencional seguindo o formato: tipo(escopo): descrição
  
  Tipos: feat, fix, docs, style, refactor, test, chore
  Retorne apenas a mensagem de commit sem formatação markdown.
```

## 📖 Uso

1. **Navegue até seu repositório git**:
   ```bash
   cd seu-projeto-git
   ```

2. **Execute o cgen**:
   ```bash
   cgen
   ```

   Ou desative o modo interativo:
   ```bash
   cgen --interactive=false
   ```
   Nesse modo, o cgen usa os padrões da config (`language`, `detail_level`, `stage_all_files`) e commita direto.

3. **Siga o fluxo interativo**:
    - **Preparar arquivos**: Escolha preparar todos os arquivos ou selecione específicos
    - **Selecione o nível de detalhe**: Mensagem curta, padrão ou detalhada
    - **Selecione o idioma**: Inglês (en-US) ou Português (pt-BR)
    - **Revise a mensagem**: IA gera uma mensagem de commit convencional
   - **Confirme ou Edite**: 
     - Pressione `C` para commitar como está
      - Pressione `E` para editar a mensagem gerada no seu editor
     - Pressione `Q` para cancelar

### Exemplo de Fluxo

```bash
$ cgen
Encontrados 3 arquivos modificados/não rastreados.
Preparar TODOS os arquivos? [S/n]: n

# Seletor interativo de arquivos aparece
Selecione arquivos para preparar:
> [x] internal/ai/ai.go
  [x] internal/config/config.go
  [ ] README.md

# Seletor de nível de detalhe
Selecione o nível de detalhe da mensagem de commit:
> Curto (apenas cabeçalho)
  Padrão (cabeçalho + corpo conciso)
  Detalhado (cabeçalho + corpo detalhado)

Gerando mensagem de commit...

--------------------------------------------------
MENSAGEM DE COMMIT GERADA:
feat(ai): adiciona suporte para configuração de modelo customizado

Implementada seleção flexível de modelo via arquivo de configuração
e atualizado padrão para gemini-2.5-flash-lite
--------------------------------------------------

[C]ommit / [E]ditar / [Q]uit (Sair): c
Commit realizado com sucesso!
```

## 🛠️ Opções de Configuração

| Opção | Padrão | Descrição |
|-------|--------|-----------|
| `google_api_key` | `$GOOGLE_API_KEY` | Sua chave de API do Google Gemini |
| `model` | `gemini-2.5-flash-lite` | Modelo Gemini a ser usado |
| `language` | `pt-BR` | Idioma da mensagem (`en-US/en_us` ou `pt-BR/pt_br`) |
| `detail_level` | `standard` | Nível de detalhe (`short`, `standard`, `detailed`) |
| `stage_all_files` | `true` | Prepara todos os arquivos modificados antes da geração |
| `prompt` | (de `internal/prompts/prompts.json`) | Prompt base para geração de IA |

### Modelos Suportados

- `gemini-2.5-flash-lite` (padrão - rápido e eficiente)
- `gemini-2.0-flash-exp`
- `gemini-pro`
- `gemini-1.5-pro`

## 📁 Estrutura do Projeto

```
commitgen/
├── cmd/
│   └── cgen/
│       └── main.go          # Ponto de entrada CLI
├── internal/
│   ├── ai/
│   │   └── ai.go            # Integração com Gemini AI
│   ├── config/
│   │   └── config.go        # Gerenciamento de configuração
│   ├── git/
│   │   └── git.go           # Wrapper de operações Git
│   ├── prompts/
│   │   ├── prompts.go       # Carregador de prompts
│   │   └── prompts.json     # Templates de prompt
│   └── ui/
│       ├── confirm.go       # Interface de confirmação de commit
│       ├── detail_selector.go # Seletor de nível de detalhe
│       ├── language_selector.go # Seletor de idioma
│       └── selector.go      # Seletor de arquivos
├── go.mod
├── go.sum
└── README.md
```

## 📄 Licença

Este projeto está licenciado sob a Licença MIT - veja abaixo para detalhes:

```
Licença MIT

Copyright (c) 2026 Contribuidores do CommitGen

É concedida permissão, gratuitamente, a qualquer pessoa que obtenha uma cópia
deste software e dos arquivos de documentação associados (o "Software"), para
lidar com o Software sem restrições, incluindo, sem limitação, os direitos
de usar, copiar, modificar, mesclar, publicar, distribuir, sublicenciar e/ou
vender cópias do Software, e permitir que as pessoas a quem o Software é
fornecido o façam, sob as seguintes condições:

O aviso de copyright acima e este aviso de permissão devem ser incluídos em
todas as cópias ou partes substanciais do Software.

O SOFTWARE É FORNECIDO "COMO ESTÁ", SEM GARANTIA DE QUALQUER TIPO, EXPRESSA
OU IMPLÍCITA, INCLUINDO, MAS NÃO SE LIMITANDO ÀS GARANTIAS DE COMERCIALIZAÇÃO,
ADEQUAÇÃO A UM DETERMINADO FIM E NÃO VIOLAÇÃO. EM NENHUM CASO OS AUTORES OU
TITULARES DE DIREITOS AUTORAIS SERÃO RESPONSÁVEIS POR QUALQUER RECLAMAÇÃO,
DANOS OU OUTRA RESPONSABILIDADE, SEJA EM AÇÃO DE CONTRATO, DELITO OU OUTRO,
DECORRENTE DE, FORA DE OU EM CONEXÃO COM O SOFTWARE OU O USO OU OUTRAS
NEGOCIAÇÕES NO SOFTWARE.
```

## 🤝 Contribuindo

Contribuições são bem-vindas! Sinta-se à vontade para enviar um Pull Request.

## 📝 Histórico de Mudanças

### v1.0.0 (Atual)
- Release inicial
- Geração de mensagens de commit com IA
- Staging interativo de arquivos
- Múltiplos níveis de detalhe
- Configurável via YAML
