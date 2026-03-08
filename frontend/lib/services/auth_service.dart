import 'dart:convert';
import 'package:shared_preferences/shared_preferences.dart';
import 'api_service.dart';
import '../models/user.dart';

class AuthService {
  final ApiService _apiService;
  final SharedPreferences prefs;

  AuthService({required ApiService apiService, required this.prefs})
      : _apiService = apiService;

  Future<AuthResponse> register({
    required String username,
    required String email,
    required String password,
  }) async {
    try {
      final response = await _apiService.post(
        '/api/v1/register',
        data: {
          'username': username,
          'email': email,
          'password': password,
        },
      );

      final authResponse = AuthResponse.fromJson(response.data['data'] ?? response.data);
      await _saveAuthData(authResponse);
      return authResponse;
    } catch (e) {
      throw _handleError(e);
    }
  }

  Future<AuthResponse> login({
    required String email,
    required String password,
  }) async {
    try {
      final response = await _apiService.post(
        '/api/v1/login',
        data: {
          'email': email,
          'password': password,
        },
      );

      final authResponse = AuthResponse.fromJson(response.data['data'] ?? response.data);
      await _saveAuthData(authResponse);
      return authResponse;
    } catch (e) {
      throw _handleError(e);
    }
  }

  Future<void> logout() async {
    await _apiService.clearAuthToken();
    await prefs.remove('user');
  }

  Future<User?> getCurrentUser() async {
    final userJson = prefs.getString('user');
    if (userJson != null) {
      return User.fromJson(jsonDecode(userJson));
    }
    return null;
  }

  Future<bool> isAuthenticated() async {
    final token = await _apiService.getAuthToken();
    return token != null;
  }

  Future<void> _saveAuthData(AuthResponse authResponse) async {
    await _apiService.setAuthToken(authResponse.token);
    await prefs.setString('user', jsonEncode(authResponse.user.toJson()));
  }

  String _handleError(dynamic error) {
    if (error is Exception) {
      return error.toString().replaceAll('Exception: ', '');
    }
    return 'An unexpected error occurred';
  }
}
