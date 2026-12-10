//! The licence boundary of D1: ort is built without `download-binaries` (no prebuilt ONNX Runtime from pyke's CDN at
//! build time); ONNX Runtime comes from the system package, loaded at run time.

use std::process::Command;

#[test]
fn no_crate_enables_download_binaries() {
    let out = Command::new(env!("CARGO"))
        .args([
            "tree",
            "-e",
            "features",
            "--locked",
            "--offline",
            "--target",
            "all",
            "--manifest-path",
        ])
        .arg(concat!(env!("CARGO_MANIFEST_DIR"), "/Cargo.toml"))
        .output()
        .expect("run cargo tree");
    let tree = String::from_utf8_lossy(&out.stdout);
    assert!(
        out.status.success(),
        "cargo tree failed: {}",
        String::from_utf8_lossy(&out.stderr)
    );
    // The tree is real: ort is there with the features this crate asks for.
    for want in [r#"ort feature "load-dynamic""#, r#"ort feature "api-30""#] {
        assert!(tree.contains(want), "missing {want}");
    }
    assert!(
        !tree.contains("download-binaries"),
        "a crate enables download-binaries:\n{tree}"
    );
    assert!(
        !tree.contains(r#"ort feature "default""#),
        "ort's default features are on"
    );
}
