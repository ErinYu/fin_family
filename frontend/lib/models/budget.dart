import 'package:json_annotation/json_annotation.dart';

part 'budget.g.dart';

enum PeriodType { daily, weekly, monthly, yearly }

@JsonSerializable()
class Budget {
  final String id;
  final String ledgerId;
  final String? categoryId;
  final String name;
  final double amount;
  final PeriodType periodType;
  final DateTime startDate;
  final DateTime? endDate;
  final double alertThreshold;
  final bool rollover;
  final DateTime createdAt;
  final DateTime updatedAt;

  // Computed fields
  final double spent;
  final double remaining;
  final double progressPercent;
  final bool isOverBudget;
  final String? categoryName;

  Budget({
    required this.id,
    required this.ledgerId,
    this.categoryId,
    required this.name,
    required this.amount,
    required this.periodType,
    required this.startDate,
    this.endDate,
    required this.alertThreshold,
    required this.rollover,
    required this.createdAt,
    required this.updatedAt,
    this.spent = 0.0,
    this.remaining = 0.0,
    this.progressPercent = 0.0,
    this.isOverBudget = false,
    this.categoryName,
  });

  factory Budget.fromJson(Map<String, dynamic> json) => _$BudgetFromJson(json);

  Map<String, dynamic> toJson() => _$BudgetToJson(this);
}
