import Foundation

public struct FindScenesOutputSteering: Codable {
    public let scope: OutputSteeringScope?
    public let segmentationStrategy: FindScenesSegmentationStrategy?
    public let titleStyle: FindScenesTitleStyle?
    public let narrationDetail: FindScenesNarrationDetail?
    public let audience: String?
    public let brandTerms: Any?
    public let topicTaxonomy: OutputSteeringTaxonomy?

    public init(
        scope: OutputSteeringScope? = nil,
        segmentationStrategy: FindScenesSegmentationStrategy? = nil,
        titleStyle: FindScenesTitleStyle? = nil,
        narrationDetail: FindScenesNarrationDetail? = nil,
        audience: String? = nil,
        brandTerms: Any? = nil,
        topicTaxonomy: OutputSteeringTaxonomy? = nil
    ) {
        self.scope = scope
        self.segmentationStrategy = segmentationStrategy
        self.titleStyle = titleStyle
        self.narrationDetail = narrationDetail
        self.audience = audience
        self.brandTerms = brandTerms
        self.topicTaxonomy = topicTaxonomy
    }

    enum CodingKeys: String, CodingKey {
        case scope
        case segmentationStrategy = "segmentation_strategy"
        case titleStyle = "title_style"
        case narrationDetail = "narration_detail"
        case audience
        case brandTerms = "brand_terms"
        case topicTaxonomy = "topic_taxonomy"
    }
}
