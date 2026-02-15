#!/bin/bash

RABBITMQ_HOST="localhost"
RABBITMQ_PORT="15672"
RABBITMQ_USER="admin"
RABBITMQ_PASS="admin123"
QUEUE_IN="tasks.in"
QUEUE_OUT="tasks.out"

echo "Criando filas no RabbitMQ..."

echo "Criando fila: $QUEUE_IN"
curl -i -u $RABBITMQ_USER:$RABBITMQ_PASS \
  -H "content-type:application/json" \
  -X PUT \
  -d '{"durable":true}' \
  http://$RABBITMQ_HOST:$RABBITMQ_PORT/api/queues/%2F/$QUEUE_IN

echo ""

echo "Criando fila: $QUEUE_OUT"
curl -i -u $RABBITMQ_USER:$RABBITMQ_PASS \
  -H "content-type:application/json" \
  -X PUT \
  -d '{"durable":true}' \
  http://$RABBITMQ_HOST:$RABBITMQ_PORT/api/queues/%2F/$QUEUE_OUT

echo ""
echo "Filas criadas com sucesso!"
