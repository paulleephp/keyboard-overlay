// Generates assets/icon.png (1024×1024) and assets/AppIcon.icns.
// Usage: swift scripts/make-icon.swift   (run from the repo root, macOS only)
import AppKit
import CoreText

let root = FileManager.default.currentDirectoryPath
let fontURL = URL(fileURLWithPath: "\(root)/assets/BarlowCondensed-BoldItalic.ttf")
CTFontManagerRegisterFontsForURL(fontURL as CFURL, .process, nil)

let size: CGFloat = 1024
// Draw into an exact 1024×1024 pixel bitmap (independent of screen scale).
let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: Int(size), pixelsHigh: Int(size),
                           bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
                           colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
rep.size = NSSize(width: size, height: size)
NSGraphicsContext.saveGraphicsState()
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
let ctx = NSGraphicsContext.current!.cgContext

// macOS icon grid: 824pt rounded square centred in 1024.
let plate = CGRect(x: 100, y: 100, width: 824, height: 824)
ctx.addPath(CGPath(roundedRect: plate, cornerWidth: 185, cornerHeight: 185, transform: nil))
ctx.setFillColor(NSColor.black.cgColor)
ctx.fillPath()

func key(_ rect: CGRect, _ label: String, pressed: Bool, fontSize: CGFloat) {
    let path = CGPath(roundedRect: rect, cornerWidth: 44, cornerHeight: 44, transform: nil)
    if pressed {
        ctx.addPath(path)
        ctx.setFillColor(NSColor.white.cgColor)
        ctx.fillPath()
    }
    ctx.addPath(path.copy(strokingWithWidth: 18, lineCap: .round, lineJoin: .round, miterLimit: 10))
    ctx.setFillColor(NSColor.white.cgColor)
    ctx.fillPath()

    let font = NSFont(name: "BarlowCondensed-BoldItalic", size: fontSize) ?? .boldSystemFont(ofSize: fontSize)
    let attrs: [NSAttributedString.Key: Any] = [
        .font: font, .foregroundColor: pressed ? NSColor.black : NSColor.white,
    ]
    let text = NSAttributedString(string: label, attributes: attrs)
    let b = text.size()
    text.draw(at: NSPoint(x: rect.midX - b.width / 2, y: rect.midY - b.height / 2))
}

// Two letter keys on top, a pressed SHIFT key below (Input Overlay style), centred.
let k: CGFloat = 270, gap: CGFloat = 44
let block = k * 2 + gap // 584 wide and tall
let x0 = (size - block) / 2, y0 = (size - block) / 2
key(CGRect(x: x0, y: y0 + k + gap, width: k, height: k), "W", pressed: false, fontSize: 200)
key(CGRect(x: x0 + k + gap, y: y0 + k + gap, width: k, height: k), "E", pressed: false, fontSize: 200)
key(CGRect(x: x0, y: y0, width: block, height: k), "SHIFT", pressed: true, fontSize: 170)

NSGraphicsContext.restoreGraphicsState()
let png = rep.representation(using: .png, properties: [:])!
try! png.write(to: URL(fileURLWithPath: "\(root)/assets/icon.png"))

// Build the .iconset and convert with iconutil.
let iconset = URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("AppIcon.iconset")
try? FileManager.default.removeItem(at: iconset)
try! FileManager.default.createDirectory(at: iconset, withIntermediateDirectories: true)
func run(_ tool: String, _ args: [String]) {
    let p = Process()
    p.executableURL = URL(fileURLWithPath: tool)
    p.arguments = args
    p.standardOutput = FileHandle.nullDevice
    try! p.run()
    p.waitUntilExit()
}
for base in [16, 32, 128, 256, 512] {
    for scale in [1, 2] {
        let name = scale == 1 ? "icon_\(base)x\(base).png" : "icon_\(base)x\(base)@2x.png"
        run("/usr/bin/sips", ["-z", "\(base * scale)", "\(base * scale)", "\(root)/assets/icon.png",
                              "--out", iconset.appendingPathComponent(name).path])
    }
}
run("/usr/bin/iconutil", ["-c", "icns", iconset.path, "-o", "\(root)/assets/AppIcon.icns"])
print("Wrote assets/icon.png and assets/AppIcon.icns")
