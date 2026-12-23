import "react-native-gesture-handler";
import "./global.css";

import { registerRootComponent } from "expo";

import { App } from "@/app";
import { addArrayByCopy } from "@/array-by-copy";

addArrayByCopy();
registerRootComponent(App);
