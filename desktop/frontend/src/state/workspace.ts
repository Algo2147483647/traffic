import type {SceneState} from './store';
import {readPreference} from '../platform/preferences';
export const workspaceState:Omit<SceneState,'city'|'snapshot'|'laneDirections'>={cameraPitch:0,showRadio:true,radioHeat:'utilization',mapView:'all',radioTerminal:'',selected:null,metroPassenger:null,layerFilter:'all',heightMin:-5,heightMax:5,showTransforms:false,showCoordinates:readPreference('traffic-show-coordinates','true')!=='false',camera:{zoom:1,panX:0,panY:0},transform:null};

export const ui = {
  settings: false,
  rail: false,
  collapsed: false,
  statsCollapsed: false,
  connection: "connecting",
  connectionLabel: "Connecting",
  error: "",
  presets: [] as Array<{
    id: string;
    name: string;
  }>,
  presetID: "",
  workers: [] as Array<{
    id: string;
    name: string;
    capability: string;
  }>,
  dispatch: [] as Array<{
    id: string;
    name: string;
  }>,
  computeHz: 0,
};
