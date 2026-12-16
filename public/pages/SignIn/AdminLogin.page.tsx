import React from "react"
import { SignInControl, TenantLogo, LegalNotice } from "@fider/components"
import { Trans } from "@lingui/react/macro"
import { useFider } from "@fider/hooks"

/** Admin login: the full sign in options (email + every provider), kept out of the public sign in modal. */
export const AdminLoginPage = () => {
  const fider = useFider()

  const redirect = new URLSearchParams(window.location.search).get("redirect")
  const redirectTo = redirect && redirect.startsWith("/") && !redirect.startsWith("//") ? fider.settings.baseURL + redirect : fider.settings.baseURL

  const onCodeVerified = () => {
    location.href = redirectTo
  }

  return (
    <div id="p-admin-login" className="page container w-max-6xl">
      <div className="h-20 text-center mb-4">
        <TenantLogo size={100} />
      </div>
      <div className="text-center w-max-4xl mx-auto mb-4">
        <p className="text-title">
          <Trans id="adminlogin.title">Administrator login</Trans>
        </p>
        <Trans id="adminlogin.text">This page is for administrators. Regular users should use the Sign in button on the main page.</Trans>
      </div>

      <SignInControl showAllMethods={true} useEmail={true} onCodeVerified={onCodeVerified} redirectTo={redirectTo} />
      <LegalNotice />
    </div>
  )
}

export default AdminLoginPage
