import type { ReactNode } from 'react';

function Icon({ children, size = 22 }: { children: ReactNode; size?: number }) {
  return (
    <svg
      viewBox="0 0 24 24" width={size} height={size} fill="none" stroke="currentColor"
      strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" className="icon"
    >
      {children}
    </svg>
  );
}

type P = { size?: number };

export const LinkIcon = (p: P) => <Icon {...p}>
  <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
  <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
</Icon>;

export const CheckIcon = (p: P) => <Icon {...p}><polyline points="20 6 9 17 4 12" /></Icon>;

export const CloseIcon = (p: P) => <Icon {...p}><path d="M18 6 6 18M6 6l12 12" /></Icon>;

export const PlusIcon = (p: P) => <Icon {...p}><path d="M12 5v14M5 12h14" /></Icon>;

export const UndoIcon = (p: P) => <Icon {...p}>
  <path d="M9 14 4 9l5-5" /><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11" />
</Icon>;

export const TrashIcon = (p: P) => <Icon {...p}>
  <path d="M3 6h18" /><path d="M8 6V4h8v2" /><path d="M19 6l-1 14H6L5 6" />
</Icon>;

export const EraserIcon = (p: P) => <Icon {...p}>
  <path d="m7 21-4.3-4.3a1 1 0 0 1 0-1.4l10-10a1 1 0 0 1 1.4 0l5.6 5.6a1 1 0 0 1 0 1.4L11 21" />
  <path d="M22 21H7" /><path d="m5 11 9 9" />
</Icon>;

export const CrownIcon = (p: P) => <Icon {...p}>
  <path d="m2 7 5 5 5-8 5 8 5-5-2 12H4z" fill="currentColor" fillOpacity=".25" />
</Icon>;

export const StarIcon = ({ filled, ...p }: P & { filled?: boolean }) => <Icon {...p}>
  <path
    d="m12 2.8 2.8 5.8 6.4.9-4.6 4.5 1.1 6.3L12 17.3l-5.7 3 1.1-6.3-4.6-4.5 6.4-.9z"
    fill={filled ? 'currentColor' : 'none'}
  />
</Icon>;

export const ThumbIcon = (p: P) => <Icon {...p}>
  <path d="M7 10v11" />
  <path d="M15 5.9 14 10h5.8a2 2 0 0 1 1.9 2.6l-2.3 7A2 2 0 0 1 17.5 21H4a1 1 0 0 1-1-1v-9a1 1 0 0 1 1-1h2.8a2 2 0 0 0 1.8-1.1L12 2a3.1 3.1 0 0 1 3 3.9z" />
</Icon>;

export const HomeIcon = (p: P) => <Icon {...p}>
  <path d="m3 10 9-7 9 7v10a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z" />
</Icon>;

export const PlayIcon = (p: P) => <Icon {...p}><path d="M7 4v16l13-8z" fill="currentColor" /></Icon>;

export const BrushIcon = (p: P) => <Icon {...p}>
  <path d="M18.4 2.6a2 2 0 0 1 3 3L12 15l-3-3z" />
  <path d="M9 12c-2 0-4 1.5-4 4 0 1.5-1 3-3 3 1.5 1.7 3.5 2 5 2 3 0 5-2 5-5z" />
</Icon>;

export const RobotIcon = (p: P) => <Icon {...p}>
  <rect x="4" y="8" width="16" height="12" rx="3" /><path d="M12 8V4" /><circle cx="12" cy="3" r="1" />
  <path d="M9 13v1M15 13v1" /><path d="M2 13v3M22 13v3" />
</Icon>;
