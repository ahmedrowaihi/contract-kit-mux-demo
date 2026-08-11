import Foundation

public struct WebhookFindKeyMomentsJob_Parameters_OutputSteering: Codable {
    public let scope: Any?
    public let selectionStrategy: WebhookFindKeyMomentsJob_Parameters_OutputSteering_SelectionStrategy?
    public let titleStyle: WebhookFindKeyMomentsJob_Parameters_OutputSteering_TitleStyle?
    public let audience: String?
    public let brandTerms: [String]?
    public let topicTaxonomy: Any?
    public let rubricPriorities: [WebhookFindKeyMomentsJob_Parameters_OutputSteering_RubricPriorities]?

    public init(
        scope: Any? = nil,
        selectionStrategy: WebhookFindKeyMomentsJob_Parameters_OutputSteering_SelectionStrategy? = nil,
        titleStyle: WebhookFindKeyMomentsJob_Parameters_OutputSteering_TitleStyle? = nil,
        audience: String? = nil,
        brandTerms: [String]? = nil,
        topicTaxonomy: Any? = nil,
        rubricPriorities: [WebhookFindKeyMomentsJob_Parameters_OutputSteering_RubricPriorities]? = nil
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
