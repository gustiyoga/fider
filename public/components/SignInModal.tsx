import React, { useEffect } from "react"
import { Modal, SignInControl, LegalFooter, TenantLogo } from "@fider/components"
import { CloseIcon } from "./common"
import { Trans } from "@lingui/react/macro"
import { HStack, VStack } from "./layout"
import { useFider } from "@fider/hooks"
import { getPrimaryOAuthProvider } from "@fider/services/oauth"

interface SignInModalProps {
  isOpen: boolean
  onClose: () => void
}

export const SignInModal: React.FC<SignInModalProps> = (props) => {
  const fider = useFider()
  // When the only way to sign in is a single custom OAuth provider (Tutorio), skip the modal and go straight to it.
  // The current page is passed as the redirect so the user comes back to where they were.
  const primaryProvider = getPrimaryOAuthProvider(fider.settings.oauth)

  useEffect(() => {
    if (props.isOpen && primaryProvider) {
      window.location.href = `${primaryProvider.url}?redirect=${encodeURIComponent(window.location.href)}`
    }
  }, [props.isOpen, primaryProvider])

  if (primaryProvider) {
    return null
  }

  const onCodeVerified = (): void => {
    // User is authenticated - close modal and reload to refresh the page
    props.onClose()
    location.reload()
  }

  return (
    <Modal.Window isOpen={props.isOpen} onClose={props.onClose}>
      <Modal.Header>
        <VStack spacing={8}>
          <HStack justify="between">
            <TenantLogo size={24} useFiderIfEmpty={true} />
            <CloseIcon closeModal={props.onClose} />
          </HStack>
          <p>
            <Trans id="modal.signin.header">Join the conversation</Trans>
          </p>
        </VStack>
      </Modal.Header>
      <Modal.Content>
        <SignInControl useEmail={true} onCodeVerified={onCodeVerified} />
      </Modal.Content>
      <LegalFooter />
    </Modal.Window>
  )
}
