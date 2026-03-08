import 'package:flutter/foundation.dart';
import '../services/api_service.dart';
import '../models/transaction.dart';

class TransactionProvider with ChangeNotifier {
  final ApiService apiService;

  List<Transaction> _transactions = [];
  bool _isLoading = false;
  String? _errorMessage;

  TransactionProvider({required this.apiService});

  List<Transaction> get transactions => _transactions;
  bool get isLoading => _isLoading;
  String? get errorMessage => _errorMessage;

  List<Transaction> getIncomeTransactions(String ledgerId) {
    return _transactions
        .where((t) => t.ledgerId == ledgerId && t.type == TransactionType.income)
        .toList();
  }

  List<Transaction> getExpenseTransactions(String ledgerId) {
    return _transactions
        .where((t) => t.ledgerId == ledgerId && t.type == TransactionType.expense)
        .toList();
  }

  Future<void> loadTransactions(String ledgerId) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await apiService.get(
        '/api/v1/transactions',
        queryParameters: {'ledger_id': ledgerId},
      );
      final List<dynamic> data = response.data['data'] ?? response.data;
      _transactions = data.map((json) => Transaction.fromJson(json)).toList();
    } catch (e) {
      _errorMessage = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<Transaction?> createTransaction(CreateTransactionRequest request) async {
    try {
      final response = await apiService.post(
        '/api/v1/transactions',
        data: request.toJson(),
      );
      final transaction = Transaction.fromJson(response.data['data'] ?? response.data);
      _transactions.insert(0, transaction);
      notifyListeners();
      return transaction;
    } catch (e) {
      _errorMessage = e.toString();
      notifyListeners();
      return null;
    }
  }

  Future<bool> deleteTransaction(String transactionId) async {
    try {
      await apiService.delete('/api/v1/transactions/$transactionId');
      _transactions.removeWhere((t) => t.id == transactionId);
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = e.toString();
      notifyListeners();
      return false;
    }
  }

  void clearError() {
    _errorMessage = null;
    notifyListeners();
  }
}
