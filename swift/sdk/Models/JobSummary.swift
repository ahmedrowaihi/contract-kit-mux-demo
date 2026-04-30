import Foundation

public struct JobSummary: Codable {
    public let id: String
    public let workflow: JobSummary_Workflow
    public let status: JobStatus
    public let createdAt: Int
    public let updatedAt: Int
    public let links: JobSummary_Links

    public init(
        id: String,
        workflow: JobSummary_Workflow,
        status: JobStatus,
        createdAt: Int,
        updatedAt: Int,
        links: JobSummary_Links
    ) {
        self.id = id
        self.workflow = workflow
        self.status = status
        self.createdAt = createdAt
        self.updatedAt = updatedAt
        self.links = links
    }

    enum CodingKeys: String, CodingKey {
        case id
        case workflow
        case status
        case createdAt = "created_at"
        case updatedAt = "updated_at"
        case links = "_links"
    }
}
