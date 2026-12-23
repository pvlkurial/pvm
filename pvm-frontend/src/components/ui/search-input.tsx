import { LuSearch, LuX } from "react-icons/lu";
import { Spinner } from "./spinner";

interface SearchInputProps {
  value: string;
  onChange: (value: string) => void;
  onClear: () => void;
  placeholder: string;
  isLoading?: boolean;
}

/** A search pill with a clear button, or a spinner in its place while loading. */
export function SearchInput({
  value,
  onChange,
  onClear,
  placeholder,
  isLoading = false,
}: SearchInputProps) {
  return (
    <label className="flex h-10 cursor-text items-center gap-3 rounded-full border border-border bg-surface-1 px-4 transition-colors hover:border-muted-foreground/40 focus-within:border-foreground">
      <LuSearch className="size-3.5 shrink-0 text-muted-foreground" />
      <input
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        aria-label={placeholder}
        className="min-w-0 flex-1 bg-transparent text-ui text-foreground outline-none placeholder:text-faint"
      />
      <span className="flex w-3.5 shrink-0 items-center justify-center">
        {isLoading ? (
          <Spinner className="size-3.5" />
        ) : (
          value && (
            <button
              type="button"
              onClick={onClear}
              aria-label="Clear search"
              className="cursor-pointer text-muted-foreground transition-colors hover:text-foreground"
            >
              <LuX className="size-3.5" />
            </button>
          )
        )}
      </span>
    </label>
  );
}
