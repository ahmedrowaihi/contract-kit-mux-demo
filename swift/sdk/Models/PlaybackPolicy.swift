import Foundation

public enum PlaybackPolicy: String, Codable {
    case public = "public"
    case signed = "signed"
    case drm = "drm"
}
