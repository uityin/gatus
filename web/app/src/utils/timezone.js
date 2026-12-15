// Display timezone: ui.timezone from the config, or the browser's own timezone when unset.
const isValidTimezone = (tz) => {
  try {
    new Intl.DateTimeFormat('en-US', { timeZone: tz })
    return true
  } catch (e) {
    return false
  }
}

const raw = (typeof window !== 'undefined' && window.config && window.config.timezone) || ''
export const configuredTimezone = raw && !raw.startsWith('{{') && isValidTimezone(raw) ? raw : ''
const browserTimezone = Intl.DateTimeFormat().resolvedOptions().timeZone

const originals = {
  toLocaleString: Date.prototype.toLocaleString,
  toLocaleDateString: Date.prototype.toLocaleDateString,
  toLocaleTimeString: Date.prototype.toLocaleTimeString,
}

// Make every toLocale*String call default to the configured timezone
export const installTimezone = () => {
  if (!configuredTimezone) return
  for (const name of Object.keys(originals)) {
    const original = originals[name]
    Date.prototype[name] = function (locales, options) {
      if (options && options.timeZone) return original.call(this, locales, options)
      return original.call(this, locales, { ...(options || {}), timeZone: configuredTimezone })
    }
  }
}

// Returns a Date whose local (browser) fields show the wall-clock time of the configured timezone.
// Used where code reads getHours() etc. directly (formatting helpers, chart axis).
export const toZoned = (input) => {
  const d = new Date(input)
  if (!configuredTimezone || isNaN(d.getTime())) return d
  const parts = {}
  for (const p of new Intl.DateTimeFormat('en-US', {
    timeZone: configuredTimezone, hourCycle: 'h23',
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit'
  }).formatToParts(d)) {
    parts[p.type] = p.value
  }
  return new Date(+parts.year, +parts.month - 1, +parts.day, +parts.hour % 24, +parts.minute, +parts.second, d.getMilliseconds())
}

// Formats a Date produced by toZoned() without shifting it a second time
export const formatZoned = (d) => originals.toLocaleString.call(d, undefined, { timeZone: browserTimezone })
