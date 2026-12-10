import json
import os
import time

import pika

QUEUE = os.getenv("RABBITMQ_QUEUE", "southpark_messages")
URL = os.getenv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")


def connect():
    while True:
        try:
            parameters = pika.URLParameters(URL)
            connection = pika.BlockingConnection(parameters)
            channel = connection.channel()
            channel.queue_declare(queue=QUEUE, durable=True)
            return connection, channel
        except pika.exceptions.AMQPConnectionError as error:
            print(f"RabbitMQ unavailable ({error}); retrying in 3 seconds", flush=True)
            time.sleep(3)


def print_message(channel, method, _properties, body):
    try:
        message = json.loads(body)
        print(f"{message['author']}: {message['body']}", flush=True)
        channel.basic_ack(delivery_tag=method.delivery_tag)
    except (json.JSONDecodeError, KeyError) as error:
        print(f"Invalid message discarded: {error}", flush=True)
        channel.basic_nack(delivery_tag=method.delivery_tag, requeue=False)


def main():
    connection, channel = connect()
    print(f"Waiting for messages on '{QUEUE}'...", flush=True)
    channel.basic_qos(prefetch_count=1)
    channel.basic_consume(queue=QUEUE, on_message_callback=print_message)
    try:
        channel.start_consuming()
    finally:
        connection.close()


if __name__ == "__main__":
    main()
