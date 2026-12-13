import { useCallback, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Calendar as CalendarIcon, ChevronLeft, ChevronRight, X } from 'lucide-react';
import { DayPicker } from 'react-day-picker';

interface DatePickerProps {
  id?: string;
  value: string;
  onChange: (nextValue: string) => void;
  onOpenChange?: (open: boolean) => void;
  placeholder?: string;
}

function parseISODate(iso: string): Date | undefined {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(iso)) return undefined;
  const [year, month, day] = iso.split('-').map(Number);
  const parsed = new Date(year, month - 1, day);
  if (
    parsed.getFullYear() !== year ||
    parsed.getMonth() !== month - 1 ||
    parsed.getDate() !== day
  ) {
    return undefined;
  }
  return parsed;
}

function formatISODate(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

export function DatePicker({
  id = 'task-due-date',
  value,
  onChange,
  onOpenChange,
  placeholder = 'YYYY-MM-DD',
}: DatePickerProps) {
  const [open, setOpen] = useState(false);
  const selectedDate = parseISODate(value);
  const [displayMonth, setDisplayMonth] = useState<Date>(() => selectedDate ?? new Date());
  const [coords, setCoords] = useState<{ top: number; left: number; openAbove: boolean }>({
    top: 0,
    left: 0,
    openAbove: false,
  });

  const anchorRef = useRef<HTMLDivElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);

  const setOpenState = useCallback(
    (next: boolean) => {
      setOpen(next);
      onOpenChange?.(next);
    },
    [onOpenChange],
  );

  const updatePosition = useCallback(() => {
    if (!anchorRef.current) return;
    const rect = anchorRef.current.getBoundingClientRect();
    const popoverWidth = 296;
    const estimatedHeight = 352;
    const spaceBelow = window.innerHeight - rect.bottom;
    const openAbove = spaceBelow < estimatedHeight && rect.top > estimatedHeight;
    const left = Math.max(12, Math.min(rect.right - popoverWidth, window.innerWidth - popoverWidth - 12));
    const top = openAbove ? rect.top - 8 : rect.bottom + 8;
    setCoords({ top, left, openAbove });
  }, []);

  useEffect(() => {
    if (selectedDate) {
      setDisplayMonth(selectedDate);
    } else if (!value) {
      setDisplayMonth(new Date());
    }
  }, [value]);

  useEffect(() => {
    if (!open) return;
    updatePosition();

    const handleOutside = (event: MouseEvent) => {
      const target = event.target as Node;
      if (
        anchorRef.current?.contains(target) ||
        popoverRef.current?.contains(target)
      ) {
        return;
      }
      setOpenState(false);
    };

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpenState(false);
      }
    };

    const handleReposition = () => updatePosition();

    document.addEventListener('mousedown', handleOutside);
    document.addEventListener('keydown', handleKeyDown);
    window.addEventListener('resize', handleReposition);
    window.addEventListener('scroll', handleReposition, true);

    return () => {
      document.removeEventListener('mousedown', handleOutside);
      document.removeEventListener('keydown', handleKeyDown);
      window.removeEventListener('resize', handleReposition);
      window.removeEventListener('scroll', handleReposition, true);
    };
  }, [open, setOpenState, updatePosition]);

  const handleSelectDay = (date: Date | undefined) => {
    if (!date) return;
    onChange(formatISODate(date));
    setOpenState(false);
  };

  const handlePickToday = () => {
    const today = new Date();
    setDisplayMonth(today);
    onChange(formatISODate(today));
    setOpenState(false);
  };

  const handleClear = () => {
    onChange('');
    setOpenState(false);
  };

  return (
    <div ref={anchorRef} className="relative mt-1">
      <div className="relative flex items-center">
        <input
          id={id}
          type="text"
          value={value}
          placeholder={placeholder}
          autoComplete="off"
          onFocus={() => setOpenState(true)}
          onClick={() => setOpenState(true)}
          onChange={(e) => onChange(e.target.value)}
          className="w-full rounded-xl border border-[#E2E8F0] bg-white py-2 pl-3 pr-14 text-sm text-[#0F172A] transition placeholder:text-[#475569]/60 focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
        />
        <div className="absolute right-2 flex items-center gap-0.5">
          {value && (
            <button
              type="button"
              aria-label="Clear date"
              onClick={handleClear}
              className="rounded-md p-1 text-[#475569] transition hover:bg-slate-100 hover:text-[#0F172A]"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          )}
          <button
            type="button"
            aria-label="Open calendar"
            aria-expanded={open}
            onClick={() => setOpenState(!open)}
            className="rounded-md p-1 text-[#475569] transition hover:bg-[#DCFCE7]/60 hover:text-[#166534]"
          >
            <CalendarIcon className="h-4 w-4" />
          </button>
        </div>
      </div>

      {open &&
        createPortal(
          <div
            ref={popoverRef}
            role="dialog"
            aria-label="Choose date"
            style={{
              top: coords.top,
              left: coords.left,
              transform: coords.openAbove ? 'translateY(-100%)' : undefined,
            }}
            className="fixed z-[60] w-[296px] overflow-hidden rounded-2xl border border-[#BBF7D0] bg-white shadow-xl"
          >
            <DayPicker
              mode="single"
              selected={selectedDate}
              onSelect={handleSelectDay}
              month={displayMonth}
              onMonthChange={setDisplayMonth}
              showOutsideDays
              components={{
                Chevron: ({ orientation, className }) =>
                  orientation === 'left' ? (
                    <ChevronLeft className={className ?? 'h-4 w-4'} />
                  ) : (
                    <ChevronRight className={className ?? 'h-4 w-4'} />
                  ),
              }}
              classNames={{
                root: 'p-3 select-none',
                months: 'relative flex flex-col',
                month: 'space-y-2.5',
                month_caption:
                  'flex h-8 items-center justify-center text-sm font-semibold text-[#0F172A]',
                caption_label: 'text-sm font-semibold text-[#0F172A]',
                nav: 'absolute inset-x-0 top-0 flex h-8 items-center justify-between px-0.5',
                button_previous:
                  'inline-flex h-7 w-7 items-center justify-center rounded-lg border border-[#E2E8F0] bg-white text-[#475569] transition hover:border-[#BBF7D0] hover:bg-[#DCFCE7]/60 hover:text-[#166534]',
                button_next:
                  'inline-flex h-7 w-7 items-center justify-center rounded-lg border border-[#E2E8F0] bg-white text-[#475569] transition hover:border-[#BBF7D0] hover:bg-[#DCFCE7]/60 hover:text-[#166534]',
                month_grid: 'w-full border-collapse',
                weekdays: 'mb-1 grid grid-cols-7',
                weekday:
                  'py-1 text-center text-[11px] font-semibold uppercase tracking-wide text-[#475569]',
                weeks: 'space-y-1',
                week: 'grid grid-cols-7',
                day: 'flex h-9 w-9 items-center justify-center rounded-lg p-0 text-center text-xs text-[#0F172A] transition-colors hover:bg-[#DCFCE7]/70',
                day_button:
                  'flex h-8 w-8 items-center justify-center rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-[#16A34A]/40',
                selected:
                  '!bg-[#16A34A] !text-white font-semibold shadow-sm hover:!bg-[#15803D]',
                today: 'bg-[#DCFCE7] font-semibold text-[#166534] ring-1 ring-[#BBF7D0]',
                outside: 'text-slate-300 hover:bg-slate-50',
                disabled: 'cursor-not-allowed text-slate-300 opacity-40 hover:bg-transparent',
              }}
            />

            <div className="flex items-center justify-between border-t border-[#E2E8F0] bg-[#F6FAF7] px-3.5 py-2">
              <button
                type="button"
                onClick={handleClear}
                className="rounded-lg px-2.5 py-1 text-xs font-medium text-[#475569] transition hover:bg-white hover:text-[#0F172A]"
              >
                Clear
              </button>
              <button
                type="button"
                onClick={handlePickToday}
                className="rounded-lg bg-[#DCFCE7] px-2.5 py-1 text-xs font-semibold text-[#166534] transition hover:bg-[#BBF7D0]/70"
              >
                Today
              </button>
            </div>
          </div>,
          document.body,
        )}
    </div>
  );
}
