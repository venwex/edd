import type {Lang} from './content';
export const STORAGE_KEY = 'scamshield.preferences.v1';
export type Preferences = {lang:Lang;size:number;completed:string[];remember:boolean};
export const defaults:Preferences = {lang:'en',size:100,completed:[],remember:false};
export function readPreferences():Preferences {
 try {const v=JSON.parse(localStorage.getItem(STORAGE_KEY)||'null');
  if(!v || v.remember!==true) return {...defaults};
  return {lang:['en','ru','kk'].includes(v.lang)?v.lang:'en',size:[100,112,125].includes(v.size)?v.size:100,completed:Array.isArray(v.completed)?v.completed.filter((x:unknown)=>typeof x==='string'&&['links','pressure','recovery'].includes(x)):[],remember:true};
 }catch{return {...defaults};}
}
export function writePreferences(p:Preferences):boolean {
 try{if(p.remember)localStorage.setItem(STORAGE_KEY,JSON.stringify(p));else localStorage.removeItem(STORAGE_KEY);return true;}catch{return false;}
}
