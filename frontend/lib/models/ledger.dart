import 'package:json_annotation/json_annotation.dart';

part 'ledger.g.dart';

enum LedgerType { personal, shared }

@JsonSerializable()
class Ledger {
  final String id;
  final String ownerId;
  final String name;
  final LedgerType type;
  final Map<String, dynamic>? settings;
  final DateTime createdAt;
  final DateTime updatedAt;

  Ledger({
    required this.id,
    required this.ownerId,
    required this.name,
    required this.type,
    this.settings,
    required this.createdAt,
    required this.updatedAt,
  });

  factory Ledger.fromJson(Map<String, dynamic> json) => _$LedgerFromJson(json);

  Map<String, dynamic> toJson() => _$LedgerToJson(this);
}
