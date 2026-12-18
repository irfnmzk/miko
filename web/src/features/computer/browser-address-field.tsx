import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { useAddressField } from "~/features/computer/use-address-field";

export function BrowserAddressField({
  url,
  onNavigate,
}: {
  url: string;
  onNavigate: (url: string) => void;
}) {
  const field = useAddressField(url, onNavigate);

  return (
    <InputGroup className="min-w-0 flex-1">
      <InputGroupInput
        aria-label="Address"
        placeholder="Search or type an address"
        spellCheck={false}
        autoComplete="off"
        value={field.value}
        onChange={(event) => field.onChange(event.target.value)}
        onFocus={(event) => event.currentTarget.select()}
        onBlur={field.onBlur}
        onKeyDown={field.onKeyDown}
      />
    </InputGroup>
  );
}
