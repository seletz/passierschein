// The app icon of the device app, from the source of the icon on the Mac.
//
//   ios-icon write|check <AppIcon.appiconset>
//
// device-app/scripts/icon.sh compiles this file together with the drawing
// part of app/Icon/render-icon.swift, without its function `plate`. So the
// passport is the same on all devices. Only the background is different: iOS
// cuts the round corners itself, so the plate fills the whole square and has
// no shadow.
//
// "write" draws the three pictures. "check" draws them again and compares
// them with the files.

import CoreGraphics
import Foundation
import ImageIO
import UniformTypeIdentifiers

enum Look: String, CaseIterable {
    case light, dark, tinted
}

let side = 1024
/// The plate on the Mac has 824 of 1024 units; here it is the whole picture.
let zoom: CGFloat = 1024 / 824

nonisolated(unsafe) var look = Look.light

/// Takes the place of `plate` in render-icon.swift. `top` and `bottom` are
/// the colours of the light icon.
func plate(_ c: Canvas, top: CGColor, bottom: CGColor) {
    let colors = switch look {
    case .light: (top, bottom)
    case .dark: (rgb(0x4A4032), rgb(0x1F1A13))
    // iOS colours the bright parts; the background stays black.
    case .tinted: (rgb(0x000000), rgb(0x000000))
    }
    let square = CGPath(rect: CGRect(x: 100, y: 100, width: 824, height: 824), transform: nil)
    c.fillGradient(square, top: colors.0, bottom: colors.1, from: 100, to: 924)
}

/// An empty picture without an alpha channel.
func context(gray: Bool = false) -> CGContext {
    CGContext(
        data: nil, width: side, height: side, bitsPerComponent: 8, bytesPerRow: 0,
        space: gray ? CGColorSpace(name: CGColorSpace.genericGrayGamma2_2)! : sRGB,
        bitmapInfo: gray ? CGImageAlphaInfo.none.rawValue : CGImageAlphaInfo.noneSkipLast.rawValue)!
}

func draw(_ wanted: Look) -> CGImage {
    look = wanted
    let ctx = context()
    ctx.interpolationQuality = .high
    ctx.translateBy(x: 0, y: CGFloat(side))
    ctx.scaleBy(x: zoom, y: -zoom)
    ctx.translateBy(x: -100, y: -100)
    // Canvas takes the scale of the shadows from its size in pixels.
    drawPassport(Canvas(ctx: ctx, pixels: Int(CGFloat(side) * zoom)))
    let image = ctx.makeImage()!
    guard wanted == .tinted else { return image }
    let gray = context(gray: true)
    gray.draw(image, in: CGRect(x: 0, y: 0, width: side, height: side))
    return gray.makeImage()!
}

/// The bytes of a picture in sRGB, four for each pixel.
func pixels(_ image: CGImage) -> [UInt8] {
    let ctx = context()
    ctx.draw(image, in: CGRect(x: 0, y: 0, width: side, height: side))
    let start = ctx.data!.assumingMemoryBound(to: UInt8.self)
    return (0..<side).flatMap { row in
        UnsafeBufferPointer(start: start + row * ctx.bytesPerRow, count: side * 4)
    }
}

func stop(_ message: String) -> Never {
    FileHandle.standardError.write(Data("ios-icon: \(message)\n".utf8))
    exit(1)
}

func write(_ image: CGImage, to file: URL) {
    guard let out = CGImageDestinationCreateWithURL(file as CFURL, UTType.png.identifier as CFString, 1, nil) else {
        stop("cannot make \(file.path)")
    }
    CGImageDestinationAddImage(out, image, nil)
    guard CGImageDestinationFinalize(out) else { stop("cannot write \(file.path)") }
}

/// Stops if the file is not the picture that the source gives now. Another
/// version of macOS can draw the edge of a shape a little differently, so a
/// few pixels may differ. A changed colour or shape is more than that.
func check(_ image: CGImage, against file: URL) {
    guard let source = CGImageSourceCreateWithURL(file as CFURL, nil),
        let stored = CGImageSourceCreateImageAtIndex(source, 0, nil)
    else { stop("cannot read \(file.path)") }
    guard stored.width == side, stored.height == side else { stop("\(file.path) is not \(side) x \(side)") }
    guard [.none, .noneSkipLast, .noneSkipFirst].contains(stored.alphaInfo) else {
        stop("\(file.path) has an alpha channel")
    }
    let (new, old) = (pixels(image), pixels(stored))
    let different = stride(from: 0, to: new.count, by: 4).count { start in
        (start..<start + 3).contains { abs(Int(new[$0]) - Int(old[$0])) > 2 }
    }
    guard different <= side * side / 1000 else {
        stop("\(file.path) is not the picture of the source (\(different) pixels differ); run mise run device-app:icon")
    }
}

let args = CommandLine.arguments
guard args.count == 3, ["write", "check"].contains(args[1]) else {
    stop("write or check, then the folder of the icon")
}
for look in Look.allCases {
    let file = URL(fileURLWithPath: args[2]).appendingPathComponent("\(look.rawValue).png")
    let image = draw(look)
    if args[1] == "write" { write(image, to: file) } else { check(image, against: file) }
}
