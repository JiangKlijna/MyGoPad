// MyGoPad Windows 11 Explorer context menu command handler.
//
// Registered as a packaged COM surrogate server (ExplorerCommandVerb.dll) by
// the MSIX sparse package created in win11menu_windows.go. Explorer calls
// IExplorerCommand::GetTitle/GetState/Invoke in the modern Windows 11 context
// menu. The DLL runs mygopad.exe next to itself (the sparse package external
// location) with the selected file paths as arguments.
//
// Build (MinGW-w64, x64):
//   g++ -shared -Os -s -std=c++17 -fno-exceptions -fno-rtti \
//       -o ExplorerCommandVerb.dll ExplorerCommandVerb.cpp \
//       -lole32 -loleaut32 -lshlwapi -lshell32 -luuid \
//       -static-libgcc -static-libstdc++ -Wl,--gc-sections
//
// Build (Zig, ARM64):
//   zig c++ -target aarch64-windows-gnu -shared -Os -s -std=c++17 \
//       -fno-exceptions -fno-rtti \
//       -o ExplorerCommandVerb_arm64.dll ExplorerCommandVerb.cpp \
//       -lole32 -loleaut32 -lshlwapi -lshell32 -luuid -Wl,--gc-sections
//
// The command CLSID must match win11CommandCLSID in win11menu_windows.go and
// the Clsid attribute in the generated AppxManifest.xml.

#define WIN32_LEAN_AND_MEAN
#ifndef UNICODE
#define UNICODE
#endif
#ifndef _UNICODE
#define _UNICODE
#endif
#include <windows.h>
#include <shobjidl.h>
#include <shlobj.h>
#include <shellapi.h>
#include <shlwapi.h>
#include <ole2.h>
#include <servprov.h>
#include <shlguid.h>
#include <exdisp.h>
#include <oleauto.h>
#include <new>
#include <wchar.h>

// shellapi.h maps ShellExecute to ShellExecuteW, which collides with the
// IShellDispatch2::ShellExecute method name.
#undef ShellExecute

// {B5C3E1A2-7D4F-4E8B-9A6C-2F1D3E4A5B6C}
static const GUID CLSID_MyGoPadCommand = {
    0xB5C3E1A2, 0x7D4F, 0x4E8B, {0x9A, 0x6C, 0x2F, 0x1D, 0x3E, 0x4A, 0x5B, 0x6C}};

static HMODULE g_module = nullptr;
static const DWORD kMaxPath = 32768;

static bool SiblingExePath(wchar_t* out, DWORD outChars) {
    wchar_t dir[4096];
    DWORD n = GetModuleFileNameW(g_module, dir, (DWORD)(sizeof(dir) / sizeof(dir[0])));
    if (n == 0 || n >= (DWORD)(sizeof(dir) / sizeof(dir[0]))) {
        return false;
    }
    dir[n] = 0;
    if (!PathRemoveFileSpecW(dir)) {
        return false;
    }
    size_t len = wcslen(dir);
    if (len + 16 >= outChars) {
        return false;
    }
    wcscpy_s(out, outChars, dir);
    if (len > 0 && out[len - 1] != L'\\') {
        if (len + 1 >= outChars) return false;
        out[len] = L'\\';
        out[len + 1] = 0;
    }
    return wcscat_s(out, outChars, L"mygopad.exe") == 0;
}

// TargetExePath returns the editor executable to start and show as the menu
// icon. The sparse package directory contains ExplorerCommandTarget.txt with
// the full path of the mygopad.exe that registered the menu; launching that
// original executable (instead of the staged sibling copy) keeps
// os.Executable() pointing at the user's real installation. If the target
// file is missing or its path no longer exists, the sibling mygopad.exe in
// the package directory is used instead.
static bool TargetExePath(wchar_t* out, DWORD outChars) {
    wchar_t dir[4096];
    DWORD n = GetModuleFileNameW(g_module, dir, (DWORD)(sizeof(dir) / sizeof(dir[0])));
    if (n > 0 && n < (DWORD)(sizeof(dir) / sizeof(dir[0]))) {
        dir[n] = 0;
        if (PathRemoveFileSpecW(dir)) {
            size_t len = wcslen(dir);
            if (len + 32 < (DWORD)(sizeof(dir) / sizeof(dir[0]))) {
                if (len > 0 && dir[len - 1] != L'\\') {
                    dir[len++] = L'\\';
                    dir[len] = 0;
                }
                wcscat_s(dir, (DWORD)(sizeof(dir) / sizeof(dir[0])), L"ExplorerCommandTarget.txt");
                HANDLE h = CreateFileW(dir, GENERIC_READ,
                                       FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE,
                                       nullptr, OPEN_EXISTING, FILE_ATTRIBUTE_NORMAL, nullptr);
                if (h != INVALID_HANDLE_VALUE) {
                    char buf[32768];
                    DWORD got = 0;
                    BOOL ok = ReadFile(h, buf, (DWORD)(sizeof(buf) - 1), &got, nullptr);
                    CloseHandle(h);
                    if (ok && got > 0) {
                        buf[got] = 0;
                        while (got > 0 && (buf[got - 1] == '\r' || buf[got - 1] == '\n' || buf[got - 1] == ' ' || buf[got - 1] == '\t')) {
                            buf[--got] = 0;
                        }
                        if (got > 0) {
                            wchar_t target[32768];
                            int w = MultiByteToWideChar(CP_UTF8, 0, buf, (int)got, target, (int)(sizeof(target) / sizeof(target[0])) - 1);
                            if (w > 0) {
                                target[w] = 0;
                                if (GetFileAttributesW(target) != INVALID_FILE_ATTRIBUTES) {
                                    DWORD need = (DWORD)w + 1;
                                    if (need <= outChars) {
                                        memcpy(out, target, need * sizeof(wchar_t));
                                        return true;
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
    return SiblingExePath(out, outChars);
}

// IsFolder reports whether item is a folder (or drive).
static bool IsFolder(IShellItem* item) {
    if (!item) return false;
    DWORD attrs = 0;
    if (FAILED(item->GetAttributes(SFGAO_FOLDER, &attrs))) return false;
    return (attrs & SFGAO_FOLDER) != 0;
}

// LaunchViaExplorer asks the Explorer window that owns the context menu to
// start the executable, like BowPad does. This avoids inheriting the sparse
// package's identity/foreground restrictions in the surrogate host. Returns
// false when the site does not expose an Explorer shell view.
static bool LaunchViaExplorer(IUnknown* site, const wchar_t* exe, const wchar_t* params) {
    if (!site || !exe || !params) return false;

    IServiceProvider* provider = nullptr;
    if (FAILED(site->QueryInterface(IID_PPV_ARGS(&provider))) || !provider) return false;

    IShellBrowser* browser = nullptr;
    HRESULT hr = provider->QueryService(SID_SShellBrowser, IID_PPV_ARGS(&browser));
    provider->Release();
    if (FAILED(hr) || !browser) return false;

    IShellView* view = nullptr;
    hr = browser->QueryActiveShellView(&view);
    browser->Release();
    if (FAILED(hr) || !view) return false;

    IDispatch* dispView = nullptr;
    hr = view->GetItemObject(SVGIO_BACKGROUND, IID_PPV_ARGS(&dispView));
    view->Release();
    if (FAILED(hr) || !dispView) return false;

    IShellFolderViewDual* folderView = nullptr;
    hr = dispView->QueryInterface(IID_PPV_ARGS(&folderView));
    dispView->Release();
    if (FAILED(hr) || !folderView) return false;

    IDispatch* dispShell = nullptr;
    hr = folderView->get_Application(&dispShell);
    folderView->Release();
    if (FAILED(hr) || !dispShell) return false;

    IShellDispatch2* shell = nullptr;
    hr = dispShell->QueryInterface(IID_PPV_ARGS(&shell));
    dispShell->Release();
    if (FAILED(hr) || !shell) return false;

    BSTR bExe = SysAllocString(exe);
    BSTR bParams = SysAllocString(params);
    BSTR bDir = SysAllocString(L"");
    BSTR bVerb = SysAllocString(L"open");
    bool ok = false;
    if (bExe && bParams && bDir && bVerb) {
        VARIANT vParams, vDir, vVerb, vShow;
        VariantInit(&vParams);
        VariantInit(&vDir);
        VariantInit(&vVerb);
        VariantInit(&vShow);
        vParams.vt = VT_BSTR;
        vParams.bstrVal = bParams;
        vDir.vt = VT_BSTR;
        vDir.bstrVal = bDir;
        vVerb.vt = VT_BSTR;
        vVerb.bstrVal = bVerb;
        vShow.vt = VT_I4;
        vShow.lVal = SW_SHOWNORMAL;
        AllowSetForegroundWindow(ASFW_ANY);
        hr = shell->ShellExecute(bExe, vParams, vDir, vVerb, vShow);
        ok = SUCCEEDED(hr);
    }
    if (bExe) SysFreeString(bExe);
    if (bParams) SysFreeString(bParams);
    if (bDir) SysFreeString(bDir);
    if (bVerb) SysFreeString(bVerb);
    shell->Release();
    return ok;
}

// LaunchDirect starts the executable with ShellExecuteExW.
static bool LaunchDirect(const wchar_t* exe, const wchar_t* params) {
    SHELLEXECUTEINFOW sei = {};
    sei.cbSize = sizeof(sei);
    sei.fMask = SEE_MASK_NOASYNC | SEE_MASK_FLAG_NO_UI;
    sei.lpVerb = L"open";
    sei.lpFile = exe;
    sei.lpParameters = params;
    sei.nShow = SW_SHOWNORMAL;
    AllowSetForegroundWindow(ASFW_ANY);
    return ShellExecuteExW(&sei) != FALSE;
}

class Command final : public IExplorerCommand, public IObjectWithSite {
    LONG ref_ = 1;
    IUnknown* site_ = nullptr;

public:
    // IUnknown
    HRESULT STDMETHODCALLTYPE QueryInterface(REFIID riid, void** ppv) override {
        if (!ppv) return E_POINTER;
        if (riid == IID_IUnknown || riid == IID_IExplorerCommand) {
            *ppv = static_cast<IExplorerCommand*>(this);
        } else if (riid == IID_IObjectWithSite) {
            *ppv = static_cast<IObjectWithSite*>(this);
        } else {
            *ppv = nullptr;
            return E_NOINTERFACE;
        }
        AddRef();
        return S_OK;
    }
    ULONG STDMETHODCALLTYPE AddRef() override {
        return (ULONG)InterlockedIncrement(&ref_);
    }
    ULONG STDMETHODCALLTYPE Release() override {
        ULONG n = (ULONG)InterlockedDecrement(&ref_);
        if (n == 0) delete this;
        return n;
    }

    // IObjectWithSite
    HRESULT STDMETHODCALLTYPE SetSite(IUnknown* site) override {
        if (site) site->AddRef();
        if (site_) site_->Release();
        site_ = site;
        return S_OK;
    }
    HRESULT STDMETHODCALLTYPE GetSite(REFIID riid, void** ppv) override {
        if (!ppv) return E_POINTER;
        if (!site_) {
            *ppv = nullptr;
            return E_NOINTERFACE;
        }
        return site_->QueryInterface(riid, ppv);
    }

    // True when the command is being queried by the classic context menu
    // (which also provides an IOleWindow site) rather than the modern Windows
    // 11 menu or the Explorer navigation tree's background menu.
    bool HiddenInClassicMenu() {
        if (!site_) return false;
        IOleWindow* oleWindow = nullptr;
        if (FAILED(site_->QueryInterface(IID_PPV_ARGS(&oleWindow))) || !oleWindow) {
            return false;
        }
        HWND hwnd = nullptr;
        HRESULT hr = oleWindow->GetWindow(&hwnd);
        oleWindow->Release();
        if (FAILED(hr) || !hwnd) return false;
        wchar_t className[64] = {0};
        if (GetClassNameW(hwnd, className, (int)(sizeof(className) / sizeof(className[0]))) == 0) {
            return true;
        }
        return wcscmp(className, L"NamespaceTreeControl") != 0;
    }

    // IExplorerCommand
    HRESULT STDMETHODCALLTYPE GetTitle(IShellItemArray* items, PWSTR* name) override {
        if (!name) return E_POINTER;
        *name = nullptr;
        bool hasFile = false;
        DWORD count = 0;
        if (items && SUCCEEDED(items->GetCount(&count))) {
            for (DWORD i = 0; i < count; i++) {
                IShellItem* item = nullptr;
                if (SUCCEEDED(items->GetItemAt(i, &item)) && item) {
                    if (!IsFolder(item)) hasFile = true;
                    item->Release();
                }
                if (hasFile) break;
            }
        }
        const wchar_t* title = hasFile ? L"Edit with MyGoPad" : L"Open Folder with MyGoPad";
        return SHStrDupW(title, name);
    }

    HRESULT STDMETHODCALLTYPE GetIcon(IShellItemArray*, PWSTR* icon) override {
        if (!icon) return E_POINTER;
        *icon = nullptr;
        wchar_t exe[32768];
        if (!TargetExePath(exe, (DWORD)(sizeof(exe) / sizeof(exe[0])))) {
            return E_NOTIMPL;
        }
        if (wcslen(exe) + 4 >= (sizeof(exe) / sizeof(exe[0]))) {
            return E_NOTIMPL;
        }
        wcscat_s(exe, L",0");
        return SHStrDupW(exe, icon);
    }

    HRESULT STDMETHODCALLTYPE GetToolTip(IShellItemArray*, PWSTR* tooltip) override {
        if (tooltip) *tooltip = nullptr;
        return E_NOTIMPL;
    }

    HRESULT STDMETHODCALLTYPE GetCanonicalName(GUID* guid) override {
        if (!guid) return E_POINTER;
        *guid = GUID_NULL;
        return S_OK;
    }

    HRESULT STDMETHODCALLTYPE GetState(IShellItemArray* items, BOOL, EXPCMDSTATE* state) override {
        if (!state) return E_POINTER;
        *state = ECS_HIDDEN;
        if (HiddenInClassicMenu()) return S_OK;
        DWORD count = 0;
        if (!items) {
            *state = ECS_ENABLED;
            return S_OK;
        }
        if (FAILED(items->GetCount(&count))) return S_OK;
        for (DWORD i = 0; i < count; i++) {
            IShellItem* item = nullptr;
            if (SUCCEEDED(items->GetItemAt(i, &item)) && item) {
                bool folder = IsFolder(item);
                item->Release();
                if (!folder) {
                    *state = ECS_ENABLED;
                    return S_OK;
                }
            }
        }
        return S_OK;
    }

    HRESULT STDMETHODCALLTYPE Invoke(IShellItemArray* items, IBindCtx*) override {
        if (!items) return S_OK;
        wchar_t exe[32768];
        if (!TargetExePath(exe, (DWORD)(sizeof(exe) / sizeof(exe[0])))) {
            return E_FAIL;
        }
        DWORD count = 0;
        if (FAILED(items->GetCount(&count))) return S_OK;
        for (DWORD i = 0; i < count; i++) {
            IShellItem* item = nullptr;
            if (FAILED(items->GetItemAt(i, &item)) || !item) continue;
            if (IsFolder(item)) {
                item->Release();
                continue;
            }
            PWSTR path = nullptr;
            HRESULT hr = item->GetDisplayName(SIGDN_FILESYSPATH, &path);
            item->Release();
            if (FAILED(hr) || !path) continue;

            size_t pathLen = wcslen(path);
            if (pathLen > 0 && pathLen + 3 < kMaxPath) {
                wchar_t params[kMaxPath + 4];
                params[0] = L'"';
                wmemcpy(params + 1, path, pathLen);
                params[pathLen + 1] = L'"';
                params[pathLen + 2] = 0;
                if (!LaunchViaExplorer(site_, exe, params)) {
                    LaunchDirect(exe, params);
                }
            }
            CoTaskMemFree(path);
        }
        return S_OK;
    }

    HRESULT STDMETHODCALLTYPE GetFlags(EXPCMDFLAGS* flags) override {
        if (!flags) return E_POINTER;
        *flags = ECF_DEFAULT;
        return S_OK;
    }

    HRESULT STDMETHODCALLTYPE EnumSubCommands(IEnumExplorerCommand** commands) override {
        if (commands) *commands = nullptr;
        return E_NOTIMPL;
    }
};

class Factory final : public IClassFactory {
    LONG ref_ = 1;

public:
    HRESULT STDMETHODCALLTYPE QueryInterface(REFIID riid, void** ppv) override {
        if (!ppv) return E_POINTER;
        if (riid == IID_IUnknown || riid == IID_IClassFactory) {
            *ppv = static_cast<IClassFactory*>(this);
            AddRef();
            return S_OK;
        }
        *ppv = nullptr;
        return E_NOINTERFACE;
    }
    ULONG STDMETHODCALLTYPE AddRef() override {
        return (ULONG)InterlockedIncrement(&ref_);
    }
    ULONG STDMETHODCALLTYPE Release() override {
        ULONG n = (ULONG)InterlockedDecrement(&ref_);
        if (n == 0) delete this;
        return n;
    }
    HRESULT STDMETHODCALLTYPE CreateInstance(IUnknown* outer, REFIID riid, void** ppv) override {
        if (outer) return CLASS_E_NOAGGREGATION;
        if (!ppv) return E_POINTER;
        Command* command = new (std::nothrow) Command();
        if (!command) return E_OUTOFMEMORY;
        HRESULT hr = command->QueryInterface(riid, ppv);
        command->Release();
        return hr;
    }
    HRESULT STDMETHODCALLTYPE LockServer(BOOL) override { return S_OK; }
};

extern "C" BOOL WINAPI DllMain(HINSTANCE instance, DWORD reason, LPVOID) {
    if (reason == DLL_PROCESS_ATTACH) {
        g_module = instance;
        DisableThreadLibraryCalls(instance);
    }
    return TRUE;
}

extern "C" __declspec(dllexport) HRESULT WINAPI DllGetClassObject(REFCLSID clsid, REFIID riid, void** ppv) {
    if (!ppv) return E_POINTER;
    *ppv = nullptr;
    if (clsid != CLSID_MyGoPadCommand) return CLASS_E_CLASSNOTAVAILABLE;
    Factory* factory = new (std::nothrow) Factory();
    if (!factory) return E_OUTOFMEMORY;
    HRESULT hr = factory->QueryInterface(riid, ppv);
    factory->Release();
    return hr;
}

extern "C" __declspec(dllexport) HRESULT WINAPI DllCanUnloadNow() {
    return S_FALSE;
}
