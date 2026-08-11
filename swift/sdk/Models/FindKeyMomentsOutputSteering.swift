import Foundation

public struct FindKeyMomentsOutputSteering: Codable {
    public let scope: Any?
    public let selectionStrategy: KeyMomentsSelectionStrategy?
    public let titleStyle: KeyMomentsTitleStyle?
    public let audience: String?
    public let brandTerms: OutputSteeringBrandTerms?
    public let topicTaxonomy: Any?
    public let rubricPriorities: [KeyMomentsRubricPriority]?

    public init(
        scope: Any? = nil,
        selectionStrategy: KeyMomentsSelectionStrategy? = nil,
        titleStyle: KeyMomentsTitleStyle? = nil,
        audience: String? = nil,
        brandTerms: OutputSteeringBrandTerms? = nil,
        topicTaxonomy: Any? = nil,
        rubricPriorities: [KeyMomentsRubricPriority]? = nil
    ) {
        self.scope = scope
        self.selectionStrategy = selectionStrategy
        self.titleStyle = titleStyle
        self.audience = audience
        self.brandTerms = brandTerms
        self.topicTaxonomy = topicTaxonomy
        self.rubricPriorities = rubricPriorities
    }

    enum CodingKeys: String, CodingKey {
        case scope
        case selectionStrategy = "selection_strategy"
        case titleStyle = "title_style"
        case audience
        case brandTerms = "brand_terms"
        case topicTaxonomy = "topic_taxonomy"
        case rubricPriorities = "rubric_priorities"
    }
}
