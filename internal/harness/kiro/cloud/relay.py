import os
import socket
import struct
import sys
import threading

listener = socket.create_server(("127.0.0.1", 0))
sending = threading.Lock()
connections = {}


def send(number, data):
    with sending:
        sys.stdout.buffer.write(struct.pack(">II", number, len(data)) + data)
        sys.stdout.buffer.flush()


def forward(number, connection):
    try:
        while data := connection.recv(32768):
            send(number, data)
    except OSError:
        pass
    connections.pop(number, None)
    connection.close()
    send(number, b"")


def accept():
    number = 0
    while True:
        connection, _ = listener.accept()
        number += 1
        connections[number] = connection
        threading.Thread(target=forward, args=(number, connection), daemon=True).start()


print(f"port {listener.getsockname()[1]}", flush=True)
threading.Thread(target=accept, daemon=True).start()
while len(header := sys.stdin.buffer.read(8)) == 8:
    number, length = struct.unpack(">II", header)
    data = sys.stdin.buffer.read(length)
    connection = connections.get(number)
    if connection is None:
        continue
    try:
        if data:
            connection.sendall(data)
        else:
            connection.shutdown(socket.SHUT_RDWR)
    except OSError:
        pass
os._exit(0)
