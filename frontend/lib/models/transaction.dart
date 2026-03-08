import 'package:json_annotation/json_annotation.dart';

part 'transaction.g.dart';

enum TransactionType { income, expense }

@JsonSerializable()
class Transaction {
  final String id;
  final String ledgerId;
  final String userId;
  final String? accountId;
  final String? categoryId;
  final TransactionType type;
  final double amount;
  final String? description;
  final DateTime occurredAt;
  final Map<String, dynamic>? metadata;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? categoryName;
  final String? accountName;

  Transaction({
    required this.id,
    required this.ledgerId,
    required this.userId,
    this.accountId,
    this.categoryId,
    required this.type,
    required this.amount,
    this.description,
    required this.occurredAt,
    this.metadata,
    required this.createdAt,
    required this.updatedAt,
    this.categoryName,
    this.accountName,
  });

  factory Transaction.fromJson(Map<String, dynamic> json) => _$TransactionFromJson(json);

  Map<String, dynamic> toJson() => _$TransactionToJson(this);
}

@JsonSerializable()
class CreateTransactionRequest {
  final String ledgerId;
  final String? accountId;
  final String? categoryId;
  final TransactionType type;
  final double amount;
  final String? description;
  final DateTime occurredAt;
  final Map<String, dynamic>? metadata;

  CreateTransactionRequest({
    required this.ledgerId,
    this.accountId,
    this.categoryId,
    required this.type,
    required this.amount,
    this.description,
    required this.occurredAt,
    this.metadata,
  });

  Map<String, dynamic> toJson() => _$CreateTransactionRequestToJson(this);
}
