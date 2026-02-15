#!/bin/bash

RABBITMQ_HOST="localhost"
RABBITMQ_PORT="15672"
RABBITMQ_USER="admin"
RABBITMQ_PASS="admin123"
QUEUE_IN="tasks.in"

# Função para publicar uma mensagem
publish_message() {
    local TASK_ID=$1
    local PAYLOAD=$2
    local PROCESSING_TIME=$3

    ESCAPED_MESSAGE="{\\\"task_id\\\":\\\"$TASK_ID\\\",\\\"payload\\\":\\\"$PAYLOAD\\\",\\\"processing_time_ms\\\":$PROCESSING_TIME}"

    curl -s -u $RABBITMQ_USER:$RABBITMQ_PASS \
      -H "Content-Type: application/json" \
      -X POST \
      -d "{\"properties\":{},\"routing_key\":\"$QUEUE_IN\",\"payload\":\"$ESCAPED_MESSAGE\",\"payload_encoding\":\"string\"}" \
      http://$RABBITMQ_HOST:$RABBITMQ_PORT/api/exchanges/%2F/amq.default/publish > /dev/null

    echo "Mensagem publicada: {\"task_id\":\"$TASK_ID\",\"payload\":\"$PAYLOAD\",\"processing_time_ms\":$PROCESSING_TIME}"
}

# Se receber argumentos, publica uma única mensagem
if [ $# -gt 0 ]; then
    TASK_ID=${1}
    PAYLOAD=${2}
    PROCESSING_TIME=${3}
    
    echo "Publicando mensagem na fila $QUEUE_IN..."
    publish_message "$TASK_ID" "$PAYLOAD" "$PROCESSING_TIME"
else
    # Se não receber argumentos, publica 10 mensagens em lote
    echo "Publicando 10 mensagens na fila $QUEUE_IN..."
    for i in {1..10}; do
        publish_message "task-$i" "processando tarefa $i" $((RANDOM % 1500 + 500))
    done
    echo "Todas as mensagens foram publicadas!"
fi