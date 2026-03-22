#!/bin/bash

# Cores para o terminal
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}===> 1. Iniciando MongoDB para testes de integração...${NC}"
docker-compose up -d mongodb

# Aguarda o MongoDB estar pronto para conexões
echo -e "${BLUE}Aguardando MongoDB subir...${NC}"
sleep 10

echo -e "${BLUE}===> 2. Executando testes de integração (Validação da Goroutine)...${NC}"
# Forçamos a URL do MongoDB para localhost para o teste rodar fora do container
export MONGODB_URL="mongodb://admin:admin@localhost:27017/auctions?authSource=admin"
go test ./internal/infra/database/auction -v

if [ $? -eq 0 ]; then
    echo -e "${GREEN}Testes passaram com sucesso!${NC}"
else
    echo -e "\033[0;31mOs testes falharam. Verifique se o MongoDB está rodando em localhost:27017${NC}"
    exit 1
fi

echo -e "${BLUE}===> 3. Subindo a aplicação completa com Docker Compose...${NC}"
docker-compose up -d --build

echo -e "${GREEN}--------------------------------------------------"
echo "A aplicação está rodando em http://localhost:8080"
echo "Para testar manualmente o fechamento automático (30s):"
echo ""
echo "1. Crie um leilão:"
echo 'curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d "{\"product_name\": \"Macbook Pro\", \"category\": \"Eletronicos\", \"description\": \"Macbook M2 semi-novo\", \"condition\": 1}"'
echo ""
echo "2. Verifique o status imediatamente (Status: 0 - Active):"
echo "curl -X GET http://localhost:8080/auction"
echo ""
echo "3. Aguarde 30 segundos e verifique novamente (Status: 1 - Completed)."
echo "--------------------------------------------------${NC}"
