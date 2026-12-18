export {}

declare global {
  interface TelegramWebApp {
    initData: string
    initDataUnsafe: {
      user?: { id: number; first_name?: string; last_name?: string; username?: string }
      auth_date?: number
      query_id?: string
    }
    colorScheme: 'light' | 'dark'
    themeParams: Record<string, string | undefined>
    isExpanded: boolean
    ready: () => void
    expand: () => void
    close: () => void
    enableClosingConfirmation?: () => void
    disableClosingConfirmation?: () => void
    MainButton?: { show: () => void; hide: () => void }
    BackButton?: {
      isVisible: boolean
      show: () => void
      hide: () => void
      onClick: (callback: () => void) => void
      offClick: (callback: () => void) => void
    }
    onEvent?: (event: string, callback: () => void) => void
    offEvent?: (event: string, callback: () => void) => void
    setHeaderColor?: (color: string) => void
    setBackgroundColor?: (color: string) => void
  }

  interface Window {
    TelegramWebviewProxy?: { postEvent: (type: string, data: string) => void }
    Telegram?: { WebApp?: TelegramWebApp }
  }
}
