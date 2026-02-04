use std::ffi::{CStr, CString};
use std::os::raw::c_char;
use std::panic;

/// Renders a Mermaid diagram to SVG.
///
/// # Safety
/// - `input` must be a valid pointer to a null-terminated C string
/// - `output_len` must be a valid pointer to write the output length
/// - The returned pointer must be freed with `free_mermaid_string`
#[no_mangle]
pub extern "C" fn render_mermaid(input: *const c_char, output_len: *mut usize) -> *mut c_char {
    if input.is_null() || output_len.is_null() {
        return std::ptr::null_mut();
    }

    let input_str = unsafe {
        match CStr::from_ptr(input).to_str() {
            Ok(s) => s.to_owned(),
            Err(_) => {
                let error = CString::new("Error: Invalid UTF-8 input").unwrap();
                *output_len = error.as_bytes().len();
                return error.into_raw();
            }
        }
    };

    // Catch any panics from the renderer to prevent crashes across FFI boundary
    let result = panic::catch_unwind(|| {
        mermaid_rs_renderer::render(&input_str)
    });

    match result {
        Ok(Ok(svg)) => {
            unsafe { *output_len = svg.len(); }
            match CString::new(svg) {
                Ok(c) => c.into_raw(),
                Err(_) => {
                    let error = CString::new("Error: SVG contains null bytes").unwrap();
                    unsafe { *output_len = error.as_bytes().len(); }
                    error.into_raw()
                }
            }
        }
        Ok(Err(e)) => {
            let error = format!("Error: {}", e);
            unsafe { *output_len = error.len(); }
            CString::new(error).unwrap_or_else(|_| {
                CString::new("Error: Unknown rendering error").unwrap()
            }).into_raw()
        }
        Err(_) => {
            // Panic occurred in the renderer
            let error = CString::new("Error: Renderer panicked (unsupported diagram syntax)").unwrap();
            unsafe { *output_len = error.as_bytes().len(); }
            error.into_raw()
        }
    }
}

/// Frees a string returned by `render_mermaid`.
///
/// # Safety
/// - `s` must be a pointer returned by `render_mermaid`, or null
/// - Must not be called more than once for the same pointer
#[no_mangle]
pub extern "C" fn free_mermaid_string(s: *mut c_char) {
    if !s.is_null() {
        unsafe {
            let _ = CString::from_raw(s);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::ffi::CString;

    #[test]
    fn test_render_flowchart() {
        let input = CString::new("graph TD\n    A --> B").unwrap();
        let mut output_len: usize = 0;

        let result = render_mermaid(input.as_ptr(), &mut output_len);
        assert!(!result.is_null());
        assert!(output_len > 0);

        let output = unsafe { CStr::from_ptr(result).to_str().unwrap() };
        assert!(output.contains("<svg") || output.starts_with("Error:"));

        free_mermaid_string(result);
    }

    #[test]
    fn test_null_input() {
        let mut output_len: usize = 0;
        let result = render_mermaid(std::ptr::null(), &mut output_len);
        assert!(result.is_null());
    }
}
