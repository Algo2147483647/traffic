import {setEndpoint} from "../features/journey/actions";
import { MapViewButtons } from "../features/city/MapViewButtons";
import { useEffect } from "react";
import { connect } from "./services";
import { emit } from "../state/store";
import { MapCanvas } from "../scene/viewport/MapCanvas";
import { SettingsButton } from "../features/settings/SettingsButton";
import { SettingsWindow } from "../features/settings/SettingsWindow";
import { RailServiceWindow } from "../features/metro/RailServiceWindow";
import { Statistics } from "../features/simulation/Statistics";
import { Inspector } from "../features/city/Inspector";
export function App() {
  useEffect(connect, []);
  useEffect(() => {
    const refresh=()=>emit();
    document.addEventListener("fullscreenchange", refresh);
    return () => document.removeEventListener("fullscreenchange", refresh);
  }, []);
  return (
    <main className="dashboard">
      <MapCanvas onEndpoint={setEndpoint} />
      <MapViewButtons />
      <SettingsButton />
      <SettingsWindow />
      <RailServiceWindow />
      <Statistics />
      <Inspector />
    </main>
  );
}
