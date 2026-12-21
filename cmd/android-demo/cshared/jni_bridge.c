//go:build android && cgo

#include "jni_bridge.h"

#include <jni.h>
#include <pthread.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

// --- Go //export functions implemented in main.go ---

extern int64_t nfNewSession(uintptr_t hostRef);
extern void    nfCloseSession(int64_t handle);
extern void    nfOnSurfaceCreated(int64_t handle, int64_t windowPtr, int32_t width, int32_t height, float density);
extern void    nfOnSurfaceChanged(int64_t handle, int32_t width, int32_t height, float density);
extern void    nfOnSurfaceDestroyed(int64_t handle);
extern void    nfOnConfigurationChanged(int64_t handle, int32_t darkMode, float fontScale);
extern int32_t nfOnFrame(int64_t handle, int64_t nowNanos);
extern void    nfOnTouch(int64_t handle, int32_t action, int32_t pointerID, float x, float y);
extern void    nfOnInsetsChanged(int64_t handle, float top, float right, float bottom, float left, float imeBottom);
extern int32_t nfOnBackPressed(int64_t handle);
extern void    nfOnCommitText(int64_t handle, char* text, int32_t textLen);
extern void    nfOnSetComposing(int64_t handle, char* text, int32_t textLen, int32_t cursorPos);
extern void    nfOnFinishComposing(int64_t handle);
extern void    nfOnDeleteSurrounding(int64_t handle, int32_t beforeLen, int32_t afterLen);
extern void    nfOnSetSelection(int64_t handle, int32_t start, int32_t end);
extern void    nfOnFileDialogResult(int64_t handle, int32_t requestID, char* path, int32_t pathLen, char* errMsg, int32_t errLen);
extern void    nfOnDeepLink(int64_t handle, char* uri, int32_t uriLen);
extern void    nfOnLifecycle(int64_t handle, int32_t state);
extern void    nfGetTextBeforeCursor(int64_t handle, int32_t maxLen, char** outBuf, int32_t* outLen);
extern void    nfGetTextAfterCursor(int64_t handle, int32_t maxLen, char** outBuf, int32_t* outLen);
extern void    nfGetSelectedText(int64_t handle, char** outBuf, int32_t* outLen);
extern int32_t nfGetSelectionStart(int64_t handle);
extern int32_t nfGetSelectionEnd(int64_t handle);
extern void    nfSelectTab(int64_t handle, char* tabID, int32_t tabIDLen);
extern void    nfLastFrameSummary(int64_t handle, char** outBuf, int32_t* outLen);

// --- Cached JVM & method IDs ---

static JavaVM* g_vm = NULL;
static pthread_key_t g_detach_key;
static pthread_once_t g_key_once = PTHREAD_ONCE_INIT;

static jmethodID g_m_request_frame = NULL;
static jmethodID g_m_set_keyboard_visible = NULL;
static jmethodID g_m_update_cursor_rect = NULL;
static jmethodID g_m_clipboard_read = NULL;
static jmethodID g_m_clipboard_write = NULL;
static jmethodID g_m_haptic = NULL;
static jmethodID g_m_open_file_dialog = NULL;
static jmethodID g_m_open_external = NULL;
static jmethodID g_m_shape_text = NULL;
static jmethodID g_m_throwable_get_message = NULL;

static void detach_thread_cb(void* arg) {
    (void)arg;
    if (g_vm != NULL) {
        (*g_vm)->DetachCurrentThread(g_vm);
    }
}

static void create_detach_key(void) {
    pthread_key_create(&g_detach_key, detach_thread_cb);
}

static JNIEnv* get_jni_env(void) {
    if (g_vm == NULL) {
        return NULL;
    }
    JNIEnv* env = NULL;
    jint rc = (*g_vm)->GetEnv(g_vm, (void**)&env, JNI_VERSION_1_6);
    if (rc == JNI_OK) {
        return env;
    }
    if (rc == JNI_EDETACHED) {
#ifdef __ANDROID__
        if ((*g_vm)->AttachCurrentThread(g_vm, &env, NULL) != JNI_OK) {
#else
        if ((*g_vm)->AttachCurrentThread(g_vm, (void**)&env, NULL) != JNI_OK) {
#endif
            return NULL;
        }
        pthread_once(&g_key_once, create_detach_key);
        pthread_setspecific(g_detach_key, (void*)1);
        return env;
    }
    return NULL;
}

JNIEXPORT jint JNICALL JNI_OnLoad(JavaVM* vm, void* reserved) {
    (void)reserved;
    g_vm = vm;
    pthread_once(&g_key_once, create_detach_key);

    JNIEnv* env = NULL;
    if ((*vm)->GetEnv(vm, (void**)&env, JNI_VERSION_1_6) != JNI_OK || env == NULL) {
        return JNI_ERR;
    }

    jclass host_cls = (*env)->FindClass(env, "dev/nativeforms/androidkit/NativeFormsHost");
    if (host_cls == NULL) {
        return JNI_ERR;
    }

    g_m_request_frame = (*env)->GetMethodID(env, host_cls, "requestFrame", "()V");
    g_m_set_keyboard_visible = (*env)->GetMethodID(env, host_cls, "setKeyboardVisible", "(ZI)V");
    g_m_update_cursor_rect = (*env)->GetMethodID(env, host_cls, "updateCursorRect", "(FFFF)V");
    g_m_clipboard_read = (*env)->GetMethodID(env, host_cls, "clipboardRead", "()Ljava/lang/String;");
    g_m_clipboard_write = (*env)->GetMethodID(env, host_cls, "clipboardWrite", "(Ljava/lang/String;)V");
    g_m_haptic = (*env)->GetMethodID(env, host_cls, "haptic", "(I)V");
    g_m_open_file_dialog = (*env)->GetMethodID(env, host_cls, "openFileDialog", "(IILjava/lang/String;)V");
    g_m_open_external = (*env)->GetMethodID(env, host_cls, "openExternal", "(Ljava/lang/String;Ljava/lang/String;)V");
    g_m_shape_text = (*env)->GetMethodID(env, host_cls, "shapeText", "(Ljava/lang/String;FF)[B");

    (*env)->DeleteLocalRef(env, host_cls);

    jclass throwable_cls = (*env)->FindClass(env, "java/lang/Throwable");
    if (throwable_cls != NULL) {
        g_m_throwable_get_message = (*env)->GetMethodID(env, throwable_cls, "getMessage", "()Ljava/lang/String;");
        (*env)->DeleteLocalRef(env, throwable_cls);
    }

    if (g_m_request_frame == NULL ||
        g_m_set_keyboard_visible == NULL ||
        g_m_update_cursor_rect == NULL ||
        g_m_clipboard_read == NULL ||
        g_m_clipboard_write == NULL ||
        g_m_haptic == NULL ||
        g_m_open_file_dialog == NULL ||
        g_m_open_external == NULL ||
        g_m_shape_text == NULL) {
        return JNI_ERR;
    }

    return JNI_VERSION_1_6;
}

// --- Standard UTF-8 <-> UTF-16 (jstring) helpers (emoji/surrogate-pair safe) ---

static char* jstring_to_utf8(JNIEnv* env, jstring jstr, int32_t* out_len) {
    *out_len = 0;
    if (jstr == NULL) {
        return NULL;
    }
    jsize u16_len = (*env)->GetStringLength(env, jstr);
    if (u16_len <= 0) {
        return NULL;
    }
    const jchar* u16 = (*env)->GetStringChars(env, jstr, NULL);
    if (u16 == NULL) {
        return NULL;
    }

    // Worst-case UTF-8 expansion from UTF-16 is 3 bytes per code unit.
    size_t cap = (size_t)u16_len * 3 + 1;
    char* buf = (char*)malloc(cap);
    if (buf == NULL) {
        (*env)->ReleaseStringChars(env, jstr, u16);
        return NULL;
    }

    size_t pos = 0;
    for (jsize i = 0; i < u16_len; i++) {
        uint32_t cp = u16[i];
        if (cp >= 0xD800 && cp <= 0xDBFF && (i + 1) < u16_len) {
            uint32_t lo = u16[i + 1];
            if (lo >= 0xDC00 && lo <= 0xDFFF) {
                cp = 0x10000 + (((cp - 0xD800) << 10) | (lo - 0xDC00));
                i++;
            }
        }
        if (cp <= 0x7F) {
            buf[pos++] = (char)cp;
        } else if (cp <= 0x7FF) {
            buf[pos++] = (char)(0xC0 | (cp >> 6));
            buf[pos++] = (char)(0x80 | (cp & 0x3F));
        } else if (cp <= 0xFFFF) {
            buf[pos++] = (char)(0xE0 | (cp >> 12));
            buf[pos++] = (char)(0x80 | ((cp >> 6) & 0x3F));
            buf[pos++] = (char)(0x80 | (cp & 0x3F));
        } else {
            buf[pos++] = (char)(0xF0 | (cp >> 18));
            buf[pos++] = (char)(0x80 | ((cp >> 12) & 0x3F));
            buf[pos++] = (char)(0x80 | ((cp >> 6) & 0x3F));
            buf[pos++] = (char)(0x80 | (cp & 0x3F));
        }
    }
    buf[pos] = '\0';
    (*env)->ReleaseStringChars(env, jstr, u16);
    *out_len = (int32_t)pos;
    return buf;
}

static jstring utf8_to_jstring(JNIEnv* env, const char* utf8, int32_t len) {
    if (utf8 == NULL || len <= 0) {
        return (*env)->NewString(env, NULL, 0);
    }

    // UTF-16 code units never exceed UTF-8 byte length.
    jchar* u16 = (jchar*)malloc((size_t)len * sizeof(jchar));
    if (u16 == NULL) {
        return (*env)->NewString(env, NULL, 0);
    }

    const uint8_t* s = (const uint8_t*)utf8;
    int32_t i = 0;
    jsize out = 0;
    while (i < len) {
        uint32_t cp = 0xFFFD;
        uint8_t b0 = s[i];
        if (b0 < 0x80) {
            cp = b0;
            i += 1;
        } else if ((b0 & 0xE0) == 0xC0 && i + 1 < len) {
            cp = ((uint32_t)(b0 & 0x1F) << 6) | (uint32_t)(s[i + 1] & 0x3F);
            i += 2;
        } else if ((b0 & 0xF0) == 0xE0 && i + 2 < len) {
            cp = ((uint32_t)(b0 & 0x0F) << 12) |
                 ((uint32_t)(s[i + 1] & 0x3F) << 6) |
                 (uint32_t)(s[i + 2] & 0x3F);
            i += 3;
        } else if ((b0 & 0xF8) == 0xF0 && i + 3 < len) {
            cp = ((uint32_t)(b0 & 0x07) << 18) |
                 ((uint32_t)(s[i + 1] & 0x3F) << 12) |
                 ((uint32_t)(s[i + 2] & 0x3F) << 6) |
                 (uint32_t)(s[i + 3] & 0x3F);
            i += 4;
        } else {
            i += 1;
        }

        if (cp <= 0xFFFF) {
            u16[out++] = (jchar)cp;
        } else if (cp <= 0x10FFFF) {
            cp -= 0x10000;
            u16[out++] = (jchar)(0xD800 + (cp >> 10));
            u16[out++] = (jchar)(0xDC00 + (cp & 0x3FF));
        } else {
            u16[out++] = (jchar)0xFFFD;
        }
    }

    jstring res = (*env)->NewString(env, u16, out);
    free(u16);
    return res;
}

static void clear_if_exception(JNIEnv* env) {
    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionClear(env);
    }
}

// --- Go -> Kotlin host callbacks ---

void nf_host_delete_global(uintptr_t host_ref) {
    if (host_ref == 0) {
        return;
    }
    JNIEnv* env = get_jni_env();
    if (env != NULL) {
        (*env)->DeleteGlobalRef(env, (jobject)host_ref);
    }
}

void nf_host_request_frame(uintptr_t host_ref) {
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;
    (*env)->CallVoidMethod(env, (jobject)host_ref, g_m_request_frame);
    clear_if_exception(env);
}

void nf_host_set_keyboard_visible(uintptr_t host_ref, int visible, int32_t input_type) {
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;
    (*env)->CallVoidMethod(env, (jobject)host_ref, g_m_set_keyboard_visible,
                           (jboolean)(visible ? JNI_TRUE : JNI_FALSE), (jint)input_type);
    clear_if_exception(env);
}

void nf_host_update_cursor_rect(uintptr_t host_ref, float x, float y, float w, float h) {
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;
    (*env)->CallVoidMethod(env, (jobject)host_ref, g_m_update_cursor_rect,
                           (jfloat)x, (jfloat)y, (jfloat)w, (jfloat)h);
    clear_if_exception(env);
}

void nf_host_clipboard_read(uintptr_t host_ref, char** out_buf, int32_t* out_len) {
    *out_buf = NULL;
    *out_len = 0;
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;
    jstring jstr = (jstring)(*env)->CallObjectMethod(env, (jobject)host_ref, g_m_clipboard_read);
    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionClear(env);
        return;
    }
    if (jstr != NULL) {
        *out_buf = jstring_to_utf8(env, jstr, out_len);
        (*env)->DeleteLocalRef(env, jstr);
    }
}

void nf_host_clipboard_write(uintptr_t host_ref, const char* text, int32_t text_len) {
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;
    jstring jtext = utf8_to_jstring(env, text, text_len);
    (*env)->CallVoidMethod(env, (jobject)host_ref, g_m_clipboard_write, jtext);
    (*env)->DeleteLocalRef(env, jtext);
    clear_if_exception(env);
}

void nf_host_haptic(uintptr_t host_ref, int32_t kind) {
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;
    (*env)->CallVoidMethod(env, (jobject)host_ref, g_m_haptic, (jint)kind);
    clear_if_exception(env);
}

void nf_host_open_file_dialog(uintptr_t host_ref, int32_t request_id, int32_t mode,
                              const char* default_name, int32_t default_name_len) {
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;
    jstring jname = utf8_to_jstring(env, default_name, default_name_len);
    (*env)->CallVoidMethod(env, (jobject)host_ref, g_m_open_file_dialog,
                           (jint)request_id, (jint)mode, jname);
    (*env)->DeleteLocalRef(env, jname);
    clear_if_exception(env);
}

int nf_host_open_external(uintptr_t host_ref, const char* uri_or_path, int32_t uri_len,
                          const char* mime_type, int32_t mime_len,
                          char** out_err, int32_t* out_err_len) {
    *out_err = NULL;
    *out_err_len = 0;
    if (host_ref == 0) return 0;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return 0;

    jstring juri = utf8_to_jstring(env, uri_or_path, uri_len);
    jstring jmime = utf8_to_jstring(env, mime_type, mime_len);
    (*env)->CallVoidMethod(env, (jobject)host_ref, g_m_open_external, juri, jmime);
    (*env)->DeleteLocalRef(env, juri);
    (*env)->DeleteLocalRef(env, jmime);

    jthrowable exc = (*env)->ExceptionOccurred(env);
    if (exc != NULL) {
        (*env)->ExceptionClear(env);
        if (g_m_throwable_get_message != NULL) {
            jstring jmsg = (jstring)(*env)->CallObjectMethod(env, exc, g_m_throwable_get_message);
            clear_if_exception(env);
            if (jmsg != NULL) {
                *out_err = jstring_to_utf8(env, jmsg, out_err_len);
                (*env)->DeleteLocalRef(env, jmsg);
            }
        }
        (*env)->DeleteLocalRef(env, exc);
        return -1;
    }
    return 0;
}

void nf_host_shape_text(uintptr_t host_ref, const char* text, int32_t text_len,
                        float size, float scale, uint8_t** out_buf, int32_t* out_len) {
    *out_buf = NULL;
    *out_len = 0;
    if (host_ref == 0) return;
    JNIEnv* env = get_jni_env();
    if (env == NULL) return;

    jstring jtext = utf8_to_jstring(env, text, text_len);
    jbyteArray jarr = (jbyteArray)(*env)->CallObjectMethod(
        env, (jobject)host_ref, g_m_shape_text, jtext, (jfloat)size, (jfloat)scale);
    (*env)->DeleteLocalRef(env, jtext);

    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionClear(env);
        return;
    }
    if (jarr != NULL) {
        jsize n = (*env)->GetArrayLength(env, jarr);
        if (n > 0) {
            uint8_t* buf = (uint8_t*)malloc((size_t)n);
            if (buf != NULL) {
                (*env)->GetByteArrayRegion(env, jarr, 0, n, (jbyte*)buf);
                *out_buf = buf;
                *out_len = (int32_t)n;
            }
        }
        (*env)->DeleteLocalRef(env, jarr);
    }
}

// --- Kotlin -> Go JNI entry points (dev.nativeforms.androidkit.JniNativeFormsBridge) ---

#define NF_JNI(ret, name) \
    JNIEXPORT ret JNICALL Java_dev_nativeforms_androidkit_JniNativeFormsBridge_##name

NF_JNI(jlong, nativeNewSession)(JNIEnv* env, jclass cls, jobject host) {
    (void)cls;
    if (host == NULL) {
        return 0;
    }
    jobject global_host = (*env)->NewGlobalRef(env, host);
    if (global_host == NULL) {
        return 0;
    }
    int64_t handle = nfNewSession((uintptr_t)global_host);
    if (handle == 0) {
        (*env)->DeleteGlobalRef(env, global_host);
        return 0;
    }
    return (jlong)handle;
}

NF_JNI(void, nativeCloseSession)(JNIEnv* env, jclass cls, jlong handle) {
    (void)env; (void)cls;
    nfCloseSession((int64_t)handle);
}

NF_JNI(void, nativeOnSurfaceCreated)(JNIEnv* env, jclass cls, jlong handle,
                                     jlong windowPtr, jint width, jint height, jfloat density) {
    (void)env; (void)cls;
    nfOnSurfaceCreated((int64_t)handle, (int64_t)windowPtr, (int32_t)width, (int32_t)height, (float)density);
}

NF_JNI(void, nativeOnSurfaceChanged)(JNIEnv* env, jclass cls, jlong handle,
                                     jint width, jint height, jfloat density) {
    (void)env; (void)cls;
    nfOnSurfaceChanged((int64_t)handle, (int32_t)width, (int32_t)height, (float)density);
}

NF_JNI(void, nativeOnSurfaceDestroyed)(JNIEnv* env, jclass cls, jlong handle) {
    (void)env; (void)cls;
    nfOnSurfaceDestroyed((int64_t)handle);
}

NF_JNI(void, nativeOnConfigurationChanged)(JNIEnv* env, jclass cls, jlong handle,
                                           jboolean darkMode, jfloat fontScale) {
    (void)env; (void)cls;
    nfOnConfigurationChanged((int64_t)handle, darkMode ? 1 : 0, (float)fontScale);
}

NF_JNI(jboolean, nativeOnFrame)(JNIEnv* env, jclass cls, jlong handle, jlong nowNanos) {
    (void)env; (void)cls;
    return nfOnFrame((int64_t)handle, (int64_t)nowNanos) ? JNI_TRUE : JNI_FALSE;
}

NF_JNI(void, nativeOnTouch)(JNIEnv* env, jclass cls, jlong handle,
                            jint action, jint pointerId, jfloat x, jfloat y) {
    (void)env; (void)cls;
    nfOnTouch((int64_t)handle, (int32_t)action, (int32_t)pointerId, (float)x, (float)y);
}

NF_JNI(void, nativeOnInsetsChanged)(JNIEnv* env, jclass cls, jlong handle,
                                    jfloat top, jfloat right, jfloat bottom, jfloat left, jfloat imeBottom) {
    (void)env; (void)cls;
    nfOnInsetsChanged((int64_t)handle, (float)top, (float)right, (float)bottom, (float)left, (float)imeBottom);
}

NF_JNI(jboolean, nativeOnBackPressed)(JNIEnv* env, jclass cls, jlong handle) {
    (void)env; (void)cls;
    return nfOnBackPressed((int64_t)handle) ? JNI_TRUE : JNI_FALSE;
}

NF_JNI(void, nativeOnCommitText)(JNIEnv* env, jclass cls, jlong handle, jstring text) {
    (void)cls;
    int32_t len = 0;
    char* utf8 = jstring_to_utf8(env, text, &len);
    nfOnCommitText((int64_t)handle, utf8, len);
    free(utf8);
}

NF_JNI(void, nativeOnSetComposing)(JNIEnv* env, jclass cls, jlong handle, jstring text, jint cursorPos) {
    (void)cls;
    int32_t len = 0;
    char* utf8 = jstring_to_utf8(env, text, &len);
    nfOnSetComposing((int64_t)handle, utf8, len, (int32_t)cursorPos);
    free(utf8);
}

NF_JNI(void, nativeOnFinishComposing)(JNIEnv* env, jclass cls, jlong handle) {
    (void)env; (void)cls;
    nfOnFinishComposing((int64_t)handle);
}

NF_JNI(void, nativeOnDeleteSurrounding)(JNIEnv* env, jclass cls, jlong handle, jint beforeLen, jint afterLen) {
    (void)env; (void)cls;
    nfOnDeleteSurrounding((int64_t)handle, (int32_t)beforeLen, (int32_t)afterLen);
}

NF_JNI(void, nativeOnSetSelection)(JNIEnv* env, jclass cls, jlong handle, jint start, jint end) {
    (void)env; (void)cls;
    nfOnSetSelection((int64_t)handle, (int32_t)start, (int32_t)end);
}

NF_JNI(void, nativeOnFileDialogResult)(JNIEnv* env, jclass cls, jlong handle,
                                       jint requestId, jstring path, jstring errMsg) {
    (void)cls;
    int32_t path_len = 0;
    int32_t err_len = 0;
    char* path_utf8 = jstring_to_utf8(env, path, &path_len);
    char* err_utf8 = jstring_to_utf8(env, errMsg, &err_len);
    nfOnFileDialogResult((int64_t)handle, (int32_t)requestId, path_utf8, path_len, err_utf8, err_len);
    free(path_utf8);
    free(err_utf8);
}

NF_JNI(void, nativeOnDeepLink)(JNIEnv* env, jclass cls, jlong handle, jstring uri) {
    (void)cls;
    int32_t len = 0;
    char* utf8 = jstring_to_utf8(env, uri, &len);
    nfOnDeepLink((int64_t)handle, utf8, len);
    free(utf8);
}

NF_JNI(void, nativeOnLifecycle)(JNIEnv* env, jclass cls, jlong handle, jint state) {
    (void)env; (void)cls;
    nfOnLifecycle((int64_t)handle, (int32_t)state);
}

NF_JNI(jstring, nativeGetTextBeforeCursor)(JNIEnv* env, jclass cls, jlong handle, jint maxLen) {
    (void)cls;
    char* buf = NULL;
    int32_t len = 0;
    nfGetTextBeforeCursor((int64_t)handle, (int32_t)maxLen, &buf, &len);
    jstring res = utf8_to_jstring(env, buf, len);
    free(buf);
    return res;
}

NF_JNI(jstring, nativeGetTextAfterCursor)(JNIEnv* env, jclass cls, jlong handle, jint maxLen) {
    (void)cls;
    char* buf = NULL;
    int32_t len = 0;
    nfGetTextAfterCursor((int64_t)handle, (int32_t)maxLen, &buf, &len);
    jstring res = utf8_to_jstring(env, buf, len);
    free(buf);
    return res;
}

NF_JNI(jstring, nativeGetSelectedText)(JNIEnv* env, jclass cls, jlong handle) {
    (void)cls;
    char* buf = NULL;
    int32_t len = 0;
    nfGetSelectedText((int64_t)handle, &buf, &len);
    jstring res = utf8_to_jstring(env, buf, len);
    free(buf);
    return res;
}

NF_JNI(jint, nativeGetSelectionStart)(JNIEnv* env, jclass cls, jlong handle) {
    (void)env; (void)cls;
    return (jint)nfGetSelectionStart((int64_t)handle);
}

NF_JNI(jint, nativeGetSelectionEnd)(JNIEnv* env, jclass cls, jlong handle) {
    (void)env; (void)cls;
    return (jint)nfGetSelectionEnd((int64_t)handle);
}

NF_JNI(void, nativeSelectTab)(JNIEnv* env, jclass cls, jlong handle, jstring tabId) {
    (void)cls;
    int32_t len = 0;
    char* utf8 = jstring_to_utf8(env, tabId, &len);
    nfSelectTab((int64_t)handle, utf8, len);
    free(utf8);
}

NF_JNI(jstring, nativeLastFrameSummary)(JNIEnv* env, jclass cls, jlong handle) {
    (void)cls;
    char* buf = NULL;
    int32_t len = 0;
    nfLastFrameSummary((int64_t)handle, &buf, &len);
    jstring res = utf8_to_jstring(env, buf, len);
    free(buf);
    return res;
}
