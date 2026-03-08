// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'budget.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

Budget _$BudgetFromJson(Map<String, dynamic> json) => Budget(
      id: json['id'] as String,
      ledgerId: json['ledger_id'] as String,
      categoryId: json['category_id'] as String?,
      name: json['name'] as String,
      amount: (json['amount'] as num).toDouble(),
      periodType: $enumDecode(_$BudgetPeriodTypeEnumMap, json['period_type']),
      startDate: DateTime.parse(json['start_date'] as String),
      endDate: json['end_date'] == null
          ? null
          : DateTime.parse(json['end_date'] as String),
      alertThreshold: (json['alert_threshold'] as num).toDouble(),
      rollover: json['rollover'] as bool? ?? false,
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
      spent: (json['spent'] as num?)?.toDouble() ?? 0.0,
      remaining: (json['remaining'] as num?)?.toDouble() ?? 0.0,
      progressPercent: (json['progress_percent'] as num?)?.toDouble() ?? 0.0,
      isOverBudget: json['is_over_budget'] as bool? ?? false,
      categoryName: json['category_name'] as String?,
    );

Map<String, dynamic> _$BudgetToJson(Budget instance) => <String, dynamic>{
      'id': instance.id,
      'ledger_id': instance.ledgerId,
      'category_id': instance.categoryId,
      'name': instance.name,
      'amount': instance.amount,
      'period_type': _$BudgetPeriodTypeEnumMap[instance.periodType]!,
      'start_date': instance.startDate.toIso8601String(),
      'end_date': instance.endDate?.toIso8601String(),
      'alert_threshold': instance.alertThreshold,
      'rollover': instance.rollover,
      'created_at': instance.createdAt.toIso8601String(),
      'updated_at': instance.updatedAt.toIso8601String(),
    };

const _$BudgetPeriodTypeEnumMap = {
  PeriodType.daily: 'daily',
  PeriodType.weekly: 'weekly',
  PeriodType.monthly: 'monthly',
  PeriodType.yearly: 'yearly',
};
