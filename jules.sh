# Maak de hoofdmap
mkdir jules-project && cd jules-project

# Maak de mappenstructuur voor de Go modules
mkdir -p cmd/jules-agent
mkdir -p internal/ai
mkdir -p internal/github
mkdir -p internal/executor
mkdir -p internal/skills
mkdir -p scripts

# Maak de mappen voor de frontend (als placeholder)
mkdir -p frontend/src

# Initialiseer de Go module
go mod init jules-project

# Voeg alle dependencies toe die we hebben besproken
go get github.com/firebase/genkit/go/genkit
go get github.com/firebase/genkit/go/plugins/googleai
go get github.com/firebase/genkit/go/plugins/vertexai
go get github.com/google/generative-ai-go/genai
go get github.com/shurcooL/githubv4
go get github.com/go-git/go-git/v5
go get github.com/go-git/go-billy/v5
go get github.com/traefik/yaegi/interp
go get github.com/traefik/yaegi/stdlib
go get golang.org/x/oauth2

# Maak de basisbestanden aan
touch cmd/jules-agent/main.go
touch internal/ai/genkit_flow.go
touch internal/github/client.go
touch internal/executor/runner.go
touch internal/skills/reviewer.go
touch Dockerfile
touch cloudbuild.yaml
touch openapi.yaml

echo "✅ Jules Project Structuur is aangemaakt!"