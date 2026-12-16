import { OAuthProviderOption } from "@fider/models"

/**
 * Returns the OAuth provider (e.g. "Sign in with Tutorio") when it is the ONLY enabled sign in provider
 * and it is a custom provider, so the sign in UI can skip Fider's own sign in modal and go straight to it.
 * Returns undefined otherwise (no provider, or several), in which case the normal modal is shown.
 */
export const getPrimaryOAuthProvider = (providers: OAuthProviderOption[] | undefined): OAuthProviderOption | undefined => {
  const enabled = (providers || []).filter((p) => p.isEnabled !== false)
  return enabled.length === 1 && enabled[0].isCustomProvider && !!enabled[0].url ? enabled[0] : undefined
}

/** Where admins sign in: shows every sign in method, including email. */
export const ADMIN_LOGIN_PATH = "/admin-login"
