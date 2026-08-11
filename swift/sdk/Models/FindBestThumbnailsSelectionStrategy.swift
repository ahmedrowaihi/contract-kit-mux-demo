import Foundation

public enum FindBestThumbnailsSelectionStrategy: String, Codable {
    case faceOrAction = "face_or_action"
    case cleanComposition = "clean_composition"
    case highContrast = "high_contrast"
    case brandSafe = "brand_safe"
    case campaignThumbnail = "campaign_thumbnail"
}
