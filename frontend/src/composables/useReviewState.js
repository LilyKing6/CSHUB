export function getReviewState(row) {
  const state = row?.review_state
  if (['approved', 'pending', 'hidden', 'rejected'].includes(state)) {
    return state
  }

  return row?.status === 1 ? 'approved' : 'hidden'
}

export function isPending(row) {
  return getReviewState(row) === 'pending'
}

export function isApproved(row) {
  return getReviewState(row) === 'approved'
}

export function getReviewLabel(row) {
  switch (getReviewState(row)) {
    case 'pending':
      return '待审'
    case 'rejected':
      return '已拒'
    case 'hidden':
      return '隐藏'
    default:
      return '正常'
  }
}

export function getReviewTagType(row) {
  switch (getReviewState(row)) {
    case 'pending':
      return 'warning'
    case 'rejected':
      return 'danger'
    case 'hidden':
      return 'info'
    default:
      return 'success'
  }
}
