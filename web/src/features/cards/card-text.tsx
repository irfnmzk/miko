export function CardText({ title }: { title: string }) {
  return (
    <p className="text-base font-semibold leading-snug text-foreground select-text wrap-anywhere">
      {title}
    </p>
  );
}
