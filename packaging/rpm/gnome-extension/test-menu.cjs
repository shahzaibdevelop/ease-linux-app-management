// Run with Node; substitutes mocks for the GNOME runtime only.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const spawned = [];
class AppMenu { constructor(){this.items=[];this.opens=0;} open(){this.opens++;return 42;} addAction(label,cb){const item={label,cb,visible:true,connect(_s,f){this.onDestroy=f;},destroy(){this.destroyed=true;this.onDestroy();}};this.items.push(item);return item;} }
const original = AppMenu.prototype.open;
const sandbox={AppMenu, Extension:class{}, Gio:{Subprocess:{new(args){spawned.push(Array.from(args));}},SubprocessFlags:{NONE:0}},Main:{overview:{hide(){}},notify(){}},console};
let code=fs.readFileSync(__dirname+'/extension.js','utf8').replace(/^import .*;$/gm,'').replace('export default class EaseRemove','globalThis.EaseRemove = class EaseRemove');vm.createContext(sandbox);vm.runInContext(code,sandbox);
const ext=new sandbox.EaseRemove();ext.enable();const menu=new AppMenu();
const app=(id,path)=>({get_id:()=>id,get_app_info:()=>({get_filename:()=>path})});
menu._app=app('sample.desktop','/usr/share/applications/sample.desktop');assert.equal(menu.open(),42);menu.open();assert.equal(menu.items.length,1);assert.equal(menu.items[0].label,'Remove application');menu.items[0].cb();assert.deepEqual(spawned[0],['/usr/bin/ease','--remove-desktop','/usr/share/applications/sample.desktop']);
menu._app=app('other.desktop','/usr/share/applications/other.desktop');menu.open();menu.items[0].cb();assert.equal(spawned[1][2],'/usr/share/applications/other.desktop');menu._app=app('ease-app-manager.desktop','/usr/share/applications/ease-app-manager.desktop');menu.open();assert.equal(menu.items[0].visible,false);menu.items[0].cb();assert.equal(spawned.length,2);ext.disable();assert.equal(AppMenu.prototype.open,original);assert.equal(menu.items[0].destroyed,true);console.log('GNOME menu mock: passed');
