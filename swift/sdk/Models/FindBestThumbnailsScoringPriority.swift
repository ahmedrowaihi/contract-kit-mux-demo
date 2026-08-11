import Foundation

public enum FindBestThumbnailsScoringPriority: String, Codable {
    case focus = "focus"
    case faceOrAction = "face_or_action"
    case composition = "composition"
    case contrastColor = "contrast_color"
    case brandFit = "brand_fit"
}
