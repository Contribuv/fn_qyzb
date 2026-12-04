// fn_qyzb UI 组件：自定义下拉、Toast、开关增强
// 用法：
//   <select id="domain" data-ui-select>...</select>   自动替换为自定义下拉
//   UI.toast('保存成功', 'success')
//   UI.syncSelect(document.getElementById('domain'))   动态 options 变化后手动刷新
(function () {
    'use strict';

    var CARET_SVG = '<svg class="ui-select-caret" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9"></polyline></svg>';
    var CHECK_SVG = '<svg class="check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>';

    function optionLabel(opt) {
        return (opt.textContent || opt.label || opt.value || '').trim();
    }

    function syncSelect(select) {
        var wrap = select._uiWrap;
        if (!wrap) return;
        var menu = wrap.querySelector('.ui-select-menu');
        var valueEl = wrap.querySelector('.ui-select-value');
        var current = select.options[select.selectedIndex];
        var text = current ? optionLabel(current) : '';

        valueEl.textContent = text || '请选择';
        valueEl.classList.toggle('placeholder', !text);

        menu.innerHTML = '';
        for (var i = 0; i < select.options.length; i++) {
            var opt = select.options[i];
            var item = document.createElement('div');
            item.className = 'ui-select-option' + (i === select.selectedIndex ? ' selected' : '') +
                (opt.disabled ? ' disabled' : '');
            item.setAttribute('role', 'option');
            item.setAttribute('aria-selected', i === select.selectedIndex ? 'true' : 'false');
            item.dataset.index = String(i);
            item.innerHTML = '<span class="ui-select-option-text"></span>' + CHECK_SVG;
            item.querySelector('.ui-select-option-text').textContent = optionLabel(opt);
            if (!opt.disabled) {
                item.addEventListener('click', function () {
                    var idx = Number(this.dataset.index);
                    select.selectedIndex = idx;
                    select.dispatchEvent(new Event('change', { bubbles: true }));
                    syncSelect(select);
                    close(wrap);
                });
            }
            menu.appendChild(item);
        }
    }

    function close(wrap) {
        wrap.classList.remove('open');
    }

    function open(wrap) {
        document.querySelectorAll('.ui-select.open').forEach(function (el) {
            if (el !== wrap) el.classList.remove('open');
        });
        wrap.classList.add('open');
    }

    function enhanceSelect(select) {
        if (select.dataset.uiEnhanced === '1') return;
        select.dataset.uiEnhanced = '1';

        var wrap = document.createElement('div');
        wrap.className = 'ui-select';
        select.parentNode.insertBefore(wrap, select);
        wrap.appendChild(select);

        var trigger = document.createElement('button');
        trigger.type = 'button';
        trigger.className = 'ui-select-trigger';
        trigger.setAttribute('aria-haspopup', 'listbox');
        trigger.innerHTML = '<span class="ui-select-value placeholder">请选择</span>' + CARET_SVG;

        var menu = document.createElement('div');
        menu.className = 'ui-select-menu';
        menu.setAttribute('role', 'listbox');

        wrap.appendChild(trigger);
        wrap.appendChild(menu);
        select._uiWrap = wrap;

        trigger.addEventListener('click', function (e) {
            e.stopPropagation();
            if (wrap.classList.contains('open')) close(wrap);
            else open(wrap);
        });

        wrap.addEventListener('keydown', function (e) {
            if (e.key === 'Escape') {
                close(wrap);
            } else if (e.key === 'Enter' || e.key === ' ') {
                if (document.activeElement === trigger) {
                    e.preventDefault();
                    if (wrap.classList.contains('open')) close(wrap);
                    else open(wrap);
                }
            } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                if (!wrap.classList.contains('open')) return;
                e.preventDefault();
                var step = e.key === 'ArrowDown' ? 1 : -1;
                var next = select.selectedIndex + step;
                if (next >= 0 && next < select.options.length && !select.options[next].disabled) {
                    select.selectedIndex = next;
                    select.dispatchEvent(new Event('change', { bubbles: true }));
                    syncSelect(select);
                }
            }
        });

        // 原生 select 被 JS 重建 options 时自动同步 UI
        if (window.MutationObserver) {
            var observer = new MutationObserver(function () {
                syncSelect(select);
            });
            observer.observe(select, { childList: true, subtree: true, attributes: true, attributeFilter: ['disabled'] });
        }

        syncSelect(select);
    }

    function enhanceAll(root) {
        (root || document).querySelectorAll('select[data-ui-select]').forEach(enhanceSelect);
    }

    // 初始化：DOM 就绪后增强，并监听后续插入
    function boot() {
        enhanceAll(document);
        if (window.MutationObserver) {
            var pending = false;
            var observer = new MutationObserver(function () {
                if (pending) return;
                pending = true;
                requestAnimationFrame(function () {
                    pending = false;
                    enhanceAll(document);
                });
            });
            observer.observe(document.body, { childList: true, subtree: true });
        }
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', boot);
    } else {
        boot();
    }

    // 点击外部 / Esc 关闭下拉
    document.addEventListener('click', function () {
        document.querySelectorAll('.ui-select.open').forEach(function (el) {
            el.classList.remove('open');
        });
    });
    document.addEventListener('keydown', function (e) {
        if (e.key === 'Escape') {
            document.querySelectorAll('.ui-select.open').forEach(function (el) {
                el.classList.remove('open');
            });
        }
    });

    // ---- Toast ----
    function toastHost() {
        var host = document.querySelector('.ui-toast-host');
        if (!host) {
            host = document.createElement('div');
            host.className = 'ui-toast-host';
            document.body.appendChild(host);
        }
        return host;
    }

    function toast(message, type) {
        if (!message) return;
        var host = toastHost();
        var el = document.createElement('div');
        el.className = 'ui-toast' + (type ? ' ui-toast-' + type : '');
        el.textContent = message;
        host.appendChild(el);
        setTimeout(function () {
            el.style.opacity = '0';
            el.style.transform = 'translateY(6px)';
            el.style.transition = 'opacity .2s, transform .2s';
            setTimeout(function () { el.remove(); }, 220);
        }, 2600);
    }

    // ---- Dialog（自定义确认框，替换原生 confirm / alert） ----
    function dialog(opts) {
        opts = opts || {};
        return new Promise(function (resolve) {
            var host = document.createElement('div');
            host.className = 'ui-dialog-host';

            var panel = document.createElement('div');
            panel.className = 'ui-dialog';
            panel.setAttribute('role', 'dialog');
            panel.setAttribute('aria-modal', 'true');

            var title = document.createElement('div');
            title.className = 'ui-dialog-title';
            title.textContent = opts.title || '提示';

            var message = document.createElement('div');
            message.className = 'ui-dialog-message';
            message.textContent = opts.message || '';

            var actions = document.createElement('div');
            actions.className = 'ui-dialog-actions';

            var cancelBtn = null;
            if (opts.cancel !== false) {
                cancelBtn = document.createElement('button');
                cancelBtn.type = 'button';
                cancelBtn.className = 'ui-btn ui-btn-default';
                cancelBtn.textContent = opts.cancelText || '取消';
            }

            var okBtn = document.createElement('button');
            okBtn.type = 'button';
            okBtn.className = 'ui-btn ' + (opts.danger ? 'ui-btn-danger' : 'ui-btn-primary');
            okBtn.textContent = opts.confirmText || '确定';

            if (cancelBtn) actions.appendChild(cancelBtn);
            actions.appendChild(okBtn);

            panel.appendChild(title);
            panel.appendChild(message);
            panel.appendChild(actions);
            host.appendChild(panel);

            var closed = false;
            function close(result) {
                if (closed) return;
                closed = true;
                host.classList.remove('open');
                document.removeEventListener('keydown', onKey);
                setTimeout(function () { host.remove(); }, 180);
                resolve(result);
            }

            function onKey(e) {
                if (e.key === 'Escape') close(false);
                else if (e.key === 'Enter') close(true);
            }

            host.addEventListener('click', function (e) {
                if (e.target === host) close(false);
            });
            if (cancelBtn) cancelBtn.addEventListener('click', function () { close(false); });
            okBtn.addEventListener('click', function () { close(true); });
            document.addEventListener('keydown', onKey);

            document.body.appendChild(host);
            requestAnimationFrame(function () {
                host.classList.add('open');
                okBtn.focus();
            });
        });
    }

    function confirmBox(opts) {
        if (typeof opts === 'string') opts = { message: opts };
        return dialog(opts);
    }

    function alertBox(opts) {
        if (typeof opts === 'string') opts = { message: opts };
        opts = opts || {};
        opts.cancel = false;
        opts.confirmText = opts.confirmText || '知道了';
        return dialog(opts);
    }

    window.UI = {
        toast: toast,
        confirm: confirmBox,
        alert: alertBox,
        dialog: dialog,
        enhanceSelect: enhanceSelect,
        syncSelect: syncSelect,
        enhanceAll: enhanceAll
    };
})();
