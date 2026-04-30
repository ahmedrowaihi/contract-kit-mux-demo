import Foundation

public enum GetThumbnail_Param_FitMode: String, Codable {
    case preserve = "preserve"
    case stretch = "stretch"
    case crop = "crop"
    case smartcrop = "smartcrop"
    case pad = "pad"
}
