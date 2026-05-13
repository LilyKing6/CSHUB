export function getEmailVerificationToken(verifyUrl) {
  if (!verifyUrl) {
    return ''
  }

  try {
    return new URL(verifyUrl, window.location.origin).searchParams.get('token') || ''
  } catch {
    return ''
  }
}
