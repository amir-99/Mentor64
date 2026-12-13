import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router";
import {
  MutationCache,
  QueryCache,
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";
import { App } from "./App";
import { RequestError } from "./api";
import "./style.css";

function expired(e: Error) {
  if (
    e instanceof RequestError &&
    e.status === 401 &&
    client.getQueryData(["session"])
  ) {
    client.setQueryData(["session"], null);
    client.removeQueries({ predicate: (q) => q.queryKey[0] !== "session" });
  }
}
const client = new QueryClient({
  defaultOptions: { queries: { retry: false } },
  queryCache: new QueryCache({ onError: expired }),
  mutationCache: new MutationCache({ onError: expired }),
});
createRoot(document.getElementById("root")!).render(
  <QueryClientProvider client={client}>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </QueryClientProvider>,
);
