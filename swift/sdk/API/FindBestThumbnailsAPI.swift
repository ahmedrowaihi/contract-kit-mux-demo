import Foundation

public protocol FindBestThumbnailsAPI {
    /// POST /robots/v0/jobs/find-best-thumbnails
    func createFindBestThumbnailsJob(
        body: CreateFindBestThumbnailsJobRequest,
        options: RequestOptions
    ) async throws -> FindBestThumbnailsJobResponse

    /// POST /robots/v0/jobs/find-best-thumbnails
    func createFindBestThumbnailsJobWithResponse(
        body: CreateFindBestThumbnailsJobRequest,
        options: RequestOptions
    ) async throws -> (FindBestThumbnailsJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
    func getFindBestThumbnailsJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> FindBestThumbnailsJobResponse

    /// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
    func getFindBestThumbnailsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (FindBestThumbnailsJobResponse, HTTPURLResponse)
}
