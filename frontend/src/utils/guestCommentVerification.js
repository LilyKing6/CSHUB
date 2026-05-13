const STORAGE_KEY = 'guest_comment_pending_verifications'

function normalizePendingVerification(input) {
  const commentType = typeof input?.comment_type === 'string' ? input.comment_type.trim() : ''
  const commentID = Number(input?.comment_id)
  const email = typeof input?.email === 'string' ? input.email.trim() : ''
  const articleSlug = typeof input?.article_slug === 'string' ? input.article_slug.trim() : ''
  const token = typeof input?.token === 'string' ? input.token.trim() : ''

  if (!commentType || !Number.isInteger(commentID) || commentID <= 0) {
    return null
  }

  return {
    comment_type: commentType,
    comment_id: commentID,
    email,
    article_slug: articleSlug,
    token
  }
}

function readPendingGuestCommentVerifications() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    const parsed = JSON.parse(raw || '[]')
    if (!Array.isArray(parsed)) {
      return []
    }

    return parsed
      .map(normalizePendingVerification)
      .filter(Boolean)
  } catch {
    return []
  }
}

function writePendingGuestCommentVerifications(list) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(list))
}

export function savePendingGuestCommentVerification(input) {
  const nextItem = normalizePendingVerification(input)
  if (!nextItem) {
    return null
  }

  const current = readPendingGuestCommentVerifications()
  const next = current.filter((item) => (
    !(item.comment_type === nextItem.comment_type && item.comment_id === nextItem.comment_id)
  ))

  next.unshift(nextItem)
  writePendingGuestCommentVerifications(next)
  return nextItem
}

export function findPendingGuestCommentVerification({ commentType = '', commentID = 0, token = '' } = {}) {
  const current = readPendingGuestCommentVerifications()

  if (commentType && Number(commentID) > 0) {
    return current.find((item) => item.comment_type === commentType && item.comment_id === Number(commentID)) || null
  }

  if (token) {
    return current.find((item) => item.token === token) || null
  }

  return current[0] || null
}

export function removePendingGuestCommentVerification({ commentType = '', commentID = 0 } = {}) {
  if (!commentType || Number(commentID) <= 0) {
    return
  }

  const next = readPendingGuestCommentVerifications().filter((item) => (
    !(item.comment_type === commentType && item.comment_id === Number(commentID))
  ))

  writePendingGuestCommentVerifications(next)
}
