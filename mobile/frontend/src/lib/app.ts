import { createContext, useContext } from "react";
import type { LibrarySection, Screen, Tab } from "../types";
import type { AppData } from "./useAppData";

export type App = AppData & {
  open: (screen: Screen) => void;
  replace: (screen: Screen) => void;
  back: () => void;
  selectTab: (tab: Tab) => void;
  librarySection: LibrarySection;
  showLibrary: (section: LibrarySection) => void;
};

export const AppContext = createContext<App | null>(null);

export function useApp(): App {
  const app = useContext(AppContext);
  if (!app) throw new Error("useApp fora do AnimeCaos");
  return app;
}
