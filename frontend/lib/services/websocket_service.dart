import 'dart:convert';
import 'package:web_socket_channel/web_socket_channel.dart';
import 'api_service.dart';

class WebSocketMessage {
  final String type;
  final Map<String, dynamic> data;
  final String? ledgerId;

  WebSocketMessage({
    required this.type,
    required this.data,
    this.ledgerId,
  });

  factory WebSocketMessage.fromJson(Map<String, dynamic> json) {
    return WebSocketMessage(
      type: json['type'] as String,
      data: json['data'] as Map<String, dynamic>,
      ledgerId: json['ledger_id'] as String?,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'type': type,
      'data': data,
      if (ledgerId != null) 'ledger_id': ledgerId,
    };
  }
}

class WebSocketService {
  WebSocketChannel? _channel;
  final _controllers = <String, List<void Function(WebSocketMessage)>>{};

  bool get isConnected => _channel != null;

  Future<void> connect(String token) async {
    final wsUrl = Uri(
      scheme: 'ws',
      host: 'localhost',
      port: 8080,
      path: '/api/v1/ws',
      queryParameters: {'token': token},
    );

    _channel = WebSocketChannel.connect(wsUrl);

    _channel!.stream.listen(
      (message) {
        final data = jsonDecode(message as String) as Map<String, dynamic>;
        final wsMessage = WebSocketMessage.fromJson(data);
        _notifyListeners(wsMessage.type, wsMessage);
      },
      onError: (error) {
        print('WebSocket error: $error');
      },
      onDone: () {
        print('WebSocket connection closed');
        _channel = null;
      },
    );
  }

  void disconnect() {
    _channel?.sink.close();
    _channel = null;
  }

  void subscribe(String messageType, void Function(WebSocketMessage) callback) {
    _controllers.putIfAbsent(messageType, () => []);
    _controllers[messageType]!.add(callback);
  }

  void unsubscribe(String messageType, void Function(WebSocketMessage) callback) {
    _controllers[messageType]?.remove(callback);
  }

  void send(WebSocketMessage message) {
    if (_channel != null) {
      _channel!.sink.add(jsonEncode(message.toJson()));
    }
  }

  void subscribeToLedger(String ledgerId) {
    send(WebSocketMessage(
      type: 'subscribe_ledger',
      data: {'ledger_id': ledgerId},
    ));
  }

  void _notifyListeners(String type, WebSocketMessage message) {
    final listeners = _controllers[type];
    if (listeners != null) {
      for (final callback in listeners) {
        callback(message);
      }
    }
  }
}
