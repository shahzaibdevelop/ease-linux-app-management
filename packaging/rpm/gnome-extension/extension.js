import Gio from 'gi://Gio';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import {AppMenu} from 'resource:///org/gnome/shell/ui/appMenu.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';

// GNOME builds context menus itself; do not rewrite third-party .desktop files.
export default class EaseRemove extends Extension {
    enable() {
        const proto = AppMenu.prototype;
        if (typeof proto.open !== 'function')
            return;
        this._original = proto.open;
        this._own = Object.getOwnPropertyDescriptor(proto, 'open');
        this._items = new Map();
        const ext = this;
        const original = this._original;
        const wrapper = function (...args) {
            try {
                if (ext._items && ext._wrapper === wrapper)
                    ext._update(this);
            } catch (e) {
                console.error(`Ease menu: ${e}`);
            }
            return original.apply(this, args);
        };
        this._wrapper = wrapper;
        proto.open = wrapper;
    }

    _path(menu) {
        const info = menu._app?.get_app_info();
        const path = info?.get_filename?.();
        if (!path || !path.startsWith('/') || !path.endsWith('.desktop') ||
            menu._app.get_id() === 'ease-app-manager.desktop')
            return null;
        return path;
    }

    _update(menu) {
        let item = this._items.get(menu);
        const path = this._path(menu);
        if (!item && path) {
            item = menu.addAction('Remove application', () => {
                const target = this._path(menu);
                if (!target)
                    return;
                try {
                    Gio.Subprocess.new(['/usr/bin/ease', '--remove-desktop', target],
                        Gio.SubprocessFlags.NONE);
                    Main.overview.hide();
                } catch (e) {
                    Main.notify('Ease', 'Could not open the application removal window.');
                    console.error(`Ease removal: ${e}`);
                }
            });
            this._items.set(menu, item);
            item.connect('destroy', () => this._items?.delete(menu));
        }
        if (item)
            item.visible = Boolean(path);
    }

    disable() {
        const proto = AppMenu.prototype;
        if (this._wrapper && proto.open === this._wrapper) {
            if (this._own)
                Object.defineProperty(proto, 'open', this._own);
            else
                delete proto.open;
        }
        if (this._items) {
            for (const item of [...this._items.values()])
                item.destroy();
            this._items.clear();
        }
        // If another extension wrapped our wrapper, keep the original callable.
        this._items = null;
        this._wrapper = null;
    }
}
