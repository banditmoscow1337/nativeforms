#ifndef NATIVEFORMS_JNI_BRIDGE_H
#define NATIVEFORMS_JNI_BRIDGE_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

void nf_host_delete_global(uintptr_t host_ref);

void nf_host_request_frame(uintptr_t host_ref);
void nf_host_set_keyboard_visible(uintptr_t host_ref, int visible, int32_t input_type);
void nf_host_update_cursor_rect(uintptr_t host_ref, float x, float y, float w, float h);
void nf_host_clipboard_read(uintptr_t host_ref, char** out_buf, int32_t* out_len);
void nf_host_clipboard_write(uintptr_t host_ref, const char* text, int32_t text_len);
void nf_host_haptic(uintptr_t host_ref, int32_t kind);
void nf_host_open_file_dialog(uintptr_t host_ref, int32_t request_id, int32_t mode, const char* default_name, int32_t default_name_len);
int  nf_host_open_external(uintptr_t host_ref, const char* uri_or_path, int32_t uri_len, const char* mime_type, int32_t mime_len, char** out_err, int32_t* out_err_len);
void nf_host_shape_text(uintptr_t host_ref, const char* text, int32_t text_len, float size, float scale, uint8_t** out_buf, int32_t* out_len);

#ifdef __cplusplus
}
#endif

#endif // NATIVEFORMS_JNI_BRIDGE_H
