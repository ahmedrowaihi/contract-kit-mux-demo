import Foundation

public extension FindBestThumbnailsAPI {
    /// POST /robots/v0/jobs/find-best-thumbnails
    func createFindBestThumbnailsJob(
        body: CreateFindBestThumbnailsJobRequest
    ) async throws -> FindBestThumbnailsJobResponse {
        return try await self.createFindBestThumbnailsJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/find-best-thumbnails
    func createFindBestThumbnailsJobWithResponse(
        body: CreateFindBestThumbnailsJobRequest
    ) async throws -> (FindBestThumbnailsJobResponse, HTTPURLResponse) {
        return try await self.createFindBestThumbnailsJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
    func getFindBestThumbnailsJob(
        JOBID: String
    ) async throws -> FindBestThumbnailsJobResponse {
        return try await self.getFindBestThumbnailsJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
    func getFindBestThumbnailsJobWithResponse(
        JOBID: String
    ) async throws -> (FindBestThumbnailsJobResponse, HTTPURLResponse) {
        return try await self.getFindBestThumbnailsJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
