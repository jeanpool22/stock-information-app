export type BadgeVariant = 'success' | 'danger' | 'info' | 'neutral'

const POSITIVE_KEYWORDS = ['buy', 'raised', 'upgrade', 'outperform']
const NEGATIVE_KEYWORDS = ['sell', 'lowered', 'downgrade', 'underperform']
const NEUTRAL_KEYWORDS = ['hold', 'neutral']

export function getBadgeVariant(text: string): BadgeVariant {
  const lowerText = text.toLowerCase()

  if (POSITIVE_KEYWORDS.some(keyword => lowerText.includes(keyword))) {
    return 'success'
  }

  if (NEGATIVE_KEYWORDS.some(keyword => lowerText.includes(keyword))) {
    return 'danger'
  }

  if (NEUTRAL_KEYWORDS.some(keyword => lowerText.includes(keyword))) {
    return 'info'
  }

  return 'neutral'
}

export function getRatingScore(rating: string): number {
  const variant = getBadgeVariant(rating)
  switch (variant) {
    case 'success': return 3
    case 'info': return 2
    case 'neutral': return 1
    case 'danger': return 0
    default: return 1
  }
}

export function getRatingDirection(priorRating: string, currentRating: string): 'up' | 'down' | 'neutral' {
  const priorScore = getRatingScore(priorRating)
  const currentScore = getRatingScore(currentRating)

  if (currentScore > priorScore) return 'up'
  if (currentScore < priorScore) return 'down'
  return 'neutral'
}

export function getPriceDirection(from: number, to: number): 'up' | 'down' | 'neutral' {
  if (to > from) return 'up'
  if (to < from) return 'down'
  return 'neutral'
}
