import type { Item } from "~/api/types";
import { TakeoverDone, TakeoverSkipped } from "~/api/types";
import { Button } from "~/components/ui/button";
import { useAnswerTakeover } from "~/features/computer/use-answer-takeover";

export function TakeoverAnswerButtons({ request }: { request: Item }) {
  const { answering, answer } = useAnswerTakeover(request);

  return (
    <>
      <Button
        size="compact"
        variant="outline"
        disabled={answering}
        onClick={() => void answer(TakeoverSkipped)}
      >
        Skip
      </Button>
      <Button
        size="compact"
        variant="outline"
        disabled={answering}
        onClick={() => void answer(TakeoverDone)}
      >
        I’m done
      </Button>
    </>
  );
}
