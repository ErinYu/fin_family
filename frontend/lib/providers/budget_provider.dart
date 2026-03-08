import 'package:flutter/foundation.dart';
import '../services/api_service.dart';
import '../models/budget.dart';

class BudgetProvider with ChangeNotifier {
  final ApiService apiService;

  List<Budget> _budgets = [];
  bool _isLoading = false;
  String? _errorMessage;

  BudgetProvider({required this.apiService});

  List<Budget> get budgets => _budgets;
  bool get isLoading => _isLoading;
  String? get errorMessage => _errorMessage;

  List<Budget> getOverBudgetBudgets(String ledgerId) {
    return _budgets
        .where((b) => b.ledgerId == ledgerId && b.isOverBudget)
        .toList();
  }

  List<Budget> getWarningBudgets(String ledgerId) {
    return _budgets
        .where((b) =>
            b.ledgerId == ledgerId &&
            !b.isOverBudget &&
            b.progressPercent >= b.alertThreshold)
        .toList();
  }

  Future<void> loadBudgets(String ledgerId) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await apiService.get(
        '/api/v1/budgets',
        queryParameters: {'ledger_id': ledgerId},
      );
      final List<dynamic> data = response.data['data'] ?? response.data;
      _budgets = data.map((json) => Budget.fromJson(json)).toList();
    } catch (e) {
      _errorMessage = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  void clearError() {
    _errorMessage = null;
    notifyListeners();
  }
}
