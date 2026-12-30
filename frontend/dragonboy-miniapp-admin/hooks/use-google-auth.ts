import * as AuthSession from 'expo-auth-session';
import * as WebBrowser from 'expo-web-browser';
import { Platform } from 'react-native';

WebBrowser.maybeCompleteAuthSession();

const discovery = {
  authorizationEndpoint: 'https://accounts.google.com/o/oauth2/v2/auth',
  tokenEndpoint: 'https://oauth2.googleapis.com/token',
};

function getClientId() {
  if (Platform.OS === 'ios') return process.env.EXPO_PUBLIC_GOOGLE_CLIENT_ID_IOS;
  if (Platform.OS === 'android') return process.env.EXPO_PUBLIC_GOOGLE_CLIENT_ID_ANDROID;
  return process.env.EXPO_PUBLIC_GOOGLE_CLIENT_ID_WEB;
}

// Google matches the redirect_uri by exact string. On web this must equal
// one of the "Authorised redirect URIs" configured on the Web OAuth client
// (origin only, no path/trailing slash) — the current route's path is not
// part of it, unlike expo-auth-session's default makeRedirectUri() on web.
function getRedirectUri() {
  if (Platform.OS === 'web') return window.location.origin;
  return AuthSession.makeRedirectUri();
}

/**
 * Manual Google OpenID Connect flow via expo-auth-session's generic AuthRequest.
 * expo-auth-session's built-in `providers/google` helper is deprecated in SDK 54,
 * so the discovery document + id_token response type are wired up by hand here.
 */
export function useGoogleAuth() {
  const clientId = getClientId();

  const [request, response, promptAsync] = AuthSession.useAuthRequest(
    {
      clientId: clientId ?? '',
      scopes: ['openid', 'profile', 'email'],
      responseType: AuthSession.ResponseType.IdToken,
      redirectUri: getRedirectUri(),
      // PKCE (code_challenge) is only valid for the authorization-code flow;
      // Google rejects it outright ("invalid_request") when response_type=id_token.
      usePKCE: false,
      extraParams: {
        nonce: Math.random().toString(36).slice(2),
      },
    },
    discovery
  );

  return {
    isConfigured: Boolean(clientId),
    request,
    response,
    promptAsync,
  };
}
