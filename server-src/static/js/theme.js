// 主题管理：默认跟随飞牛 fnOS 系统主题，用户也可手动切换 浅色 / 深色 / 跟随系统
// 存储键：fn_qyzb_theme = 'light' | 'dark' | 'auto'
//
// 飞牛官方主题机制（参考 fnOS 前端实现）：
//   localStorage['os-theme-mode']（旧键 'fnos-theme-mode'）：
//     10 = 浅色，20 = 深色，30 = 跟随系统
//   桌面（非 /biz 路径）实际主题通过 document.body 的 theme-mode="dark" 属性表示：
//     有该属性 = 暗色，无该属性 = 浅色
//   选择“跟随系统”时，飞牛会监听 prefers-color-scheme 并更新 body 属性。
//
// 本脚本放在 <head> 中 CSS 之后同步加载，可在 body 渲染前设置 data-theme，避免首屏闪烁。
(function () {
    'use strict';

    var STORAGE_KEY = 'fn_qyzb_theme';
    var FN_MODE_KEYS = ['os-theme-mode', 'fnos-theme-mode'];
    var FN_LIGHT = 10;
    var FN_DARK = 20;
    var FN_OS = 30;

    function readStore(store, key) {
        try {
            return store ? store.getItem(key) : null;
        } catch (e) {
            return null;
        }
    }

    function getStored() {
        return readStore(window.localStorage, STORAGE_KEY);
    }

    // 获取承载应用的飞牛父窗口（应用通常以同源 iframe 嵌入 fnOS 桌面）
    function getHostWindow() {
        try {
            if (window.parent && window.parent !== window) {
                // 访问一次父文档，确认同源可读
                void window.parent.document.documentElement;
                return window.parent;
            }
        } catch (e) { /* 跨域或沙箱，回退到自身 */ }
        return window;
    }

    // 读取飞牛主题模式：10 / 20 / 30，读不到返回 null
    function getFnOSMode() {
        var host = getHostWindow();
        var stores = [window.localStorage];
        if (host !== window) stores.push(host.localStorage);

        for (var i = 0; i < stores.length; i++) {
            for (var j = 0; j < FN_MODE_KEYS.length; j++) {
                var raw = readStore(stores[i], FN_MODE_KEYS[j]);
                if (raw !== null && raw !== '') {
                    var n = Number(raw);
                    if (n === FN_LIGHT || n === FN_DARK || n === FN_OS) return n;
                }
            }
        }
        return null;
    }

    // 判断宿主当前实际是否为暗色
    function hostIsDark() {
        var host = getHostWindow();

        try {
            var body = host.document.body;
            if (body) {
                if (body.getAttribute('theme-mode') === 'dark') return true;
                if (body.hasAttribute('theme-mode')) return false;
            }
        } catch (e) { /* 忽略 */ }

        // 部分页面用 html.dark / data-theme="dark"
        try {
            var root = host.document.documentElement;
            if (root) {
                if (root.classList.contains('dark')) return true;
                if (root.getAttribute('data-theme') === 'dark') return true;
            }
        } catch (e) { /* 忽略 */ }

        // 最后回退到系统主题
        return !!(host.matchMedia && host.matchMedia('(prefers-color-scheme: dark)').matches);
    }

    // 根据模式解析出实际生效主题
    function resolve(mode) {
        if (mode === 'dark') return 'dark';
        if (mode === 'light') return 'light';

        // auto：优先跟随飞牛官方主题
        var fnMode = getFnOSMode();
        if (fnMode === FN_DARK) return 'dark';
        if (fnMode === FN_LIGHT) return 'light';
        if (fnMode === FN_OS) return hostIsDark() ? 'dark' : 'light';

        // 非飞牛环境（例如直接访问登录页）：跟随系统
        return hostIsDark() ? 'dark' : 'light';
    }

    // 应用到 <html>
    function apply(mode) {
        var actual = resolve(mode);
        document.documentElement.setAttribute('data-theme', actual);
        document.documentElement.style.colorScheme = actual; // 让浏览器原生控件（滚动条等）跟随
        // 同步飞牛约定的 body 属性，便于页面内组件/inspector 识别
        if (document.body) {
            if (actual === 'dark') document.body.setAttribute('theme-mode', 'dark');
            else document.body.removeAttribute('theme-mode');
        }
    }

    // 当前模式：light / dark / auto
    function getMode() {
        var m = getStored();
        return (m === 'light' || m === 'dark' || m === 'auto') ? m : 'auto';
    }

    function setMode(mode) {
        try {
            localStorage.setItem(STORAGE_KEY, mode);
        } catch (e) { /* 忽略隐私模式等写入失败 */ }
        apply(mode);
        notify();
    }

    // 三态循环：auto → 浅色 → 深色 → auto
    function cycle() {
        var cur = getMode();
        if (cur === 'auto') setMode('light');
        else if (cur === 'light') setMode('dark');
        else setMode('auto');
    }

    var listeners = [];
    function notify() {
        for (var i = 0; i < listeners.length; i++) listeners[i]();
    }
    function onChange(fn) {
        if (typeof fn === 'function') listeners.push(fn);
    }

    // ===== 首屏立即执行 =====
    apply(getMode());

    // ===== 跟随飞牛主题变化 =====
    // 1) 父页面 body[theme-mode] / class 变化（飞牛切换主题、跟随系统时都会更新）
    function watchHostTheme() {
        var host = getHostWindow();
        if (host === window || !host.MutationObserver) return;
        try {
            var body = host.document.body;
            if (!body) return;
            var observer = new host.MutationObserver(function () {
                if (getMode() === 'auto') apply('auto');
            });
            observer.observe(body, { attributes: true, attributeFilter: ['theme-mode', 'class'] });
        } catch (e) { /* 忽略 */ }
    }
    watchHostTheme();

    // 2) localStorage 主题键变化（父页面写入时会在 iframe 触发 storage 事件）
    window.addEventListener('storage', function (e) {
        if (!e || e.key === null || e.key === STORAGE_KEY ||
            FN_MODE_KEYS.indexOf(e.key) !== -1) {
            apply(getMode());
        }
    });

    // 3) 系统主题变化（飞牛“跟随系统”或独立打开应用时）
    if (window.matchMedia) {
        var mq = window.matchMedia('(prefers-color-scheme: dark)');
        var handler = function () {
            if (getMode() === 'auto') apply('auto');
        };
        if (mq.addEventListener) mq.addEventListener('change', handler);
        else if (mq.addListener) mq.addListener(handler);
    }

    window.ThemeManager = {
        getMode: getMode,
        setMode: setMode,
        cycle: cycle,
        getActual: function () { return resolve(getMode()); },
        getFnOSMode: getFnOSMode,
        onChange: onChange
    };

    // ===== 主题切换按钮自动绑定（页面中放置 <button class="theme-toggle" id="themeToggle">） =====
    var MODE_LABEL = { auto: '跟随系统', light: '浅色', dark: '深色' };

    function refreshToggleUI() {
        var btn = document.getElementById('themeToggle');
        if (!btn) return;
        var mode = getMode();
        btn.setAttribute('data-mode', mode);
        btn.setAttribute('data-actual', resolve(mode));
        btn.title = '主题：' + (MODE_LABEL[mode] || mode) + '（点击切换）';
    }

    document.addEventListener('DOMContentLoaded', function () {
        // body 已就绪，补一次应用与父页面监听
        apply(getMode());
        watchHostTheme();

        var btn = document.getElementById('themeToggle');
        if (btn) {
            btn.addEventListener('click', function () {
                cycle();
                refreshToggleUI();
            });
            refreshToggleUI();
        }
    });

    onChange(function () {
        if (document.readyState !== 'loading') refreshToggleUI();
    });
})();
