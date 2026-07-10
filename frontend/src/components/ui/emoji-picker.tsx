import { useState, useRef, useEffect } from "react"

const EMOJI_CATEGORIES = [
  {
    name: "Smileys",
    emojis: ["😀", "😃", "😄", "😁", "😅", "😂", "🤣", "😊", "😇", "🙂", "😉", "😌", "😍", "🥰", "😘", "😗", "😋", "😛", "😜", "🤪", "😝", "🤑", "🤗", "🤭", "🫣", "🤫", "🤔", "🫡", "🤐", "😐", "😑", "😶", "😏", "😒", "🙄", "😬", "🤥", "😌", "😔", "😪", "🤤", "😴", "😷", "🤒", "🤕", "🤢", "🤮", "🥴", "😵", "🤯", "🤠", "🥳", "😎", "🤓", "🧐"],
  },
  {
    name: "Gestures",
    emojis: ["👍", "👎", "👊", "✊", "🤛", "🤜", "👏", "🙌", "👐", "🤲", "🤝", "🙏", "✌️", "🤞", "🫰", "🤟", "🤘", "🤙", "👈", "👉", "👆", "🖕", "👇", "🫵", "👍🏻", "👍🏼", "👍🏽", "👍🏾", "👍🏿"],
  },
  {
    name: "Hearts",
    emojis: ["❤️", "🧡", "💛", "💚", "💙", "💜", "🖤", "🤍", "🤎", "💕", "💞", "💗", "💖", "💘", "💝", "❣️", "💟", "♥️", "🫶"],
  },
  {
    name: "Objects",
    emojis: ["🎉", "🎊", "🎈", "🔥", "⭐", "✨", "💯", "💪", "🏆", "👑", "💎", "🔮", "🪄", "🎁", "💻", "📱", "💡", "📸", "🎵", "🎶", "📝", "💰", "🔒", "🔓", "🗝️", "🔑", "🛡️", "🎯", "🧩", "🎨"],
  },
  {
    name: "Nature",
    emojis: ["☀️", "🌈", "🌊", "🌙", "⭐", "☁️", "🌍", "🌺", "🌸", "🌻", "🌹", "🌷", "🌿", "🍀", "🌵", "🌴", "🍁", "🍂", "🐶", "🐱", "🐼", "🐨", "🐯", "🦁", "🐮", "🦊", "🐰", "🐸", "🦄", "🐧"],
  },
]

interface EmojiPickerProps {
  onEmojiSelect: (emoji: string) => void
  open: boolean
  onClose: () => void
  triggerRef: React.RefObject<HTMLButtonElement | null>
}

export function EmojiPicker({ onEmojiSelect, open, onClose, triggerRef }: EmojiPickerProps) {
  const [category, setCategory] = useState(0)
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (
        ref.current &&
        !ref.current.contains(e.target as Node) &&
        triggerRef.current &&
        !triggerRef.current.contains(e.target as Node)
      ) {
        onClose()
      }
    }
    if (open) {
      document.addEventListener("mousedown", handleClickOutside)
    }
    return () => document.removeEventListener("mousedown", handleClickOutside)
  }, [open, onClose, triggerRef])

  if (!open) return null

  return (
    <div
      ref={ref}
      className="absolute bottom-full left-0 mb-2 bg-background border rounded-2xl shadow-2xl w-80 z-50 overflow-hidden"
    >
      <div className="flex gap-1 p-2 border-b overflow-x-auto">
        {EMOJI_CATEGORIES.map((cat, i) => (
          <button
            key={cat.name}
            onClick={() => setCategory(i)}
            className={`px-2 py-1 text-xs rounded-lg whitespace-nowrap transition-colors ${
              i === category ? "bg-primary text-primary-foreground" : "hover:bg-accent text-muted-foreground"
            }`}
          >
            {cat.name}
          </button>
        ))}
      </div>
      <div className="grid grid-cols-8 gap-0.5 p-2 max-h-48 overflow-y-auto">
        {EMOJI_CATEGORIES[category].emojis.map((emoji) => (
          <button
            key={emoji}
            onClick={() => {
              onEmojiSelect(emoji)
              onClose()
            }}
            className="aspect-square grid place-items-center text-lg hover:bg-accent rounded-lg transition-colors"
          >
            {emoji}
          </button>
        ))}
      </div>
    </div>
  )
}
