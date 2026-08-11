import Foundation

public struct FindBestThumbnailsJobOutputs_BestThumbnails_Subscores: Codable {
    public let focus: Double
    public let faceOrAction: Double
    public let composition: Double
    public let contrastColor: Double
    public let brandFit: Double

    public init(
        focus: Double,
        faceOrAction: Double,
        composition: Double,
        contrastColor: Double,
        brandFit: Double
    ) {
        self.focus = focus
        self.faceOrAction = faceOrAction
        self.composition = composition
        self.contrastColor = contrastColor
        self.brandFit = brandFit
    }

    enum CodingKeys: String, CodingKey {
        case focus
        case faceOrAction = "face_or_action"
        case composition
        case contrastColor = "contrast_color"
        case brandFit = "brand_fit"
    }
}
